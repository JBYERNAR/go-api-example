package postgrestest

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
)

type QueryExpectation struct {
	SQL     string
	Args    []any
	Columns []string
	Rows    [][]any
	Err     error
}

type ExecExpectation struct {
	SQL          string
	Args         []any
	RowsAffected int64
	Err          error
}

type Script struct {
	Queries []QueryExpectation
	Execs   []ExecExpectation
}

type Handle struct {
	DB     *sql.DB
	state  *state
	dsn    string
	closer func()
	closed atomic.Bool
}

type state struct {
	mu         sync.Mutex
	queries    []QueryExpectation
	execs      []ExecExpectation
	queryIndex int
	execIndex  int
}

type stubDriver struct{}

type stubConn struct {
	state *state
}

type stubRows struct {
	columns []string
	rows    [][]any
	index   int
}

type stubResult struct {
	rowsAffected int64
}

var (
	registerDriver sync.Once
	scripts        sync.Map
	nextDSN        atomic.Int64
)

func Open(script Script) (*Handle, error) {
	registerDriver.Do(func() {
		sql.Register("postgrestest", stubDriver{})
	})

	dsn := fmt.Sprintf("script-%d", nextDSN.Add(1))
	current := &state{
		queries: append([]QueryExpectation(nil), script.Queries...),
		execs:   append([]ExecExpectation(nil), script.Execs...),
	}
	scripts.Store(dsn, current)

	db, err := sql.Open("postgrestest", dsn)
	if err != nil {
		scripts.Delete(dsn)
		return nil, err
	}

	return &Handle{
		DB:    db,
		state: current,
		dsn:   dsn,
		closer: func() {
			scripts.Delete(dsn)
		},
	}, nil
}

func (h *Handle) Close() error {
	if h == nil || h.closed.Swap(true) {
		return nil
	}

	var err error
	if h.DB != nil {
		err = h.DB.Close()
	}
	if h.closer != nil {
		h.closer()
	}
	if assertErr := h.state.assertDone(); err == nil {
		err = assertErr
	}
	return err
}

func (d stubDriver) Open(name string) (driver.Conn, error) {
	value, ok := scripts.Load(name)
	if !ok {
		return nil, fmt.Errorf("postgrestest: unknown script %q", name)
	}

	return &stubConn{state: value.(*state)}, nil
}

func (c *stubConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("postgrestest: prepared statements are not supported")
}

func (c *stubConn) Close() error {
	return nil
}

func (c *stubConn) Begin() (driver.Tx, error) {
	return nil, errors.New("postgrestest: transactions are not supported")
}

func (c *stubConn) Ping(context.Context) error {
	return nil
}

func (c *stubConn) CheckNamedValue(*driver.NamedValue) error {
	return nil
}

func (c *stubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	expectation, err := c.state.nextQuery(query, args)
	if err != nil {
		return nil, err
	}
	if expectation.Err != nil {
		return nil, expectation.Err
	}

	return &stubRows{
		columns: append([]string(nil), expectation.Columns...),
		rows:    append([][]any(nil), expectation.Rows...),
	}, nil
}

func (c *stubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	expectation, err := c.state.nextExec(query, args)
	if err != nil {
		return nil, err
	}
	if expectation.Err != nil {
		return nil, expectation.Err
	}

	return stubResult{rowsAffected: expectation.RowsAffected}, nil
}

func (s *state) nextQuery(query string, args []driver.NamedValue) (QueryExpectation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.queryIndex >= len(s.queries) {
		return QueryExpectation{}, fmt.Errorf("postgrestest: unexpected query %q", normalizeSQL(query))
	}

	expectation := s.queries[s.queryIndex]
	s.queryIndex++

	if err := compareExpectation(expectation.SQL, expectation.Args, query, args); err != nil {
		return QueryExpectation{}, err
	}

	return expectation, nil
}

func (s *state) nextExec(query string, args []driver.NamedValue) (ExecExpectation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.execIndex >= len(s.execs) {
		return ExecExpectation{}, fmt.Errorf("postgrestest: unexpected exec %q", normalizeSQL(query))
	}

	expectation := s.execs[s.execIndex]
	s.execIndex++

	if err := compareExpectation(expectation.SQL, expectation.Args, query, args); err != nil {
		return ExecExpectation{}, err
	}

	return expectation, nil
}

func (s *state) assertDone() error {
	if s == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if remaining := len(s.queries) - s.queryIndex; remaining > 0 {
		return fmt.Errorf("postgrestest: %d query expectations were not used", remaining)
	}
	if remaining := len(s.execs) - s.execIndex; remaining > 0 {
		return fmt.Errorf("postgrestest: %d exec expectations were not used", remaining)
	}

	return nil
}

func compareExpectation(expectedSQL string, expectedArgs []any, actualSQL string, actualArgs []driver.NamedValue) error {
	if normalizeSQL(expectedSQL) != normalizeSQL(actualSQL) {
		return fmt.Errorf("postgrestest: sql mismatch: got %q want %q", normalizeSQL(actualSQL), normalizeSQL(expectedSQL))
	}

	gotArgs := make([]any, 0, len(actualArgs))
	for _, arg := range actualArgs {
		gotArgs = append(gotArgs, arg.Value)
	}

	if !reflect.DeepEqual(gotArgs, expectedArgs) {
		return fmt.Errorf("postgrestest: args mismatch: got %#v want %#v", gotArgs, expectedArgs)
	}

	return nil
}

func normalizeSQL(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func (r *stubRows) Columns() []string {
	return append([]string(nil), r.columns...)
}

func (r *stubRows) Close() error {
	return nil
}

func (r *stubRows) Next(dest []driver.Value) error {
	if r.index >= len(r.rows) {
		return io.EOF
	}

	current := r.rows[r.index]
	r.index++

	for i := range dest {
		dest[i] = nil
	}
	for i, value := range current {
		dest[i] = driver.Value(value)
	}

	return nil
}

func (r stubResult) LastInsertId() (int64, error) {
	return 0, errors.New("postgrestest: last insert id is not supported")
}

func (r stubResult) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}
