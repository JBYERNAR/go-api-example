package ordercli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	domainorder "github.com/JBYERNAR/go-clean-architecture-example/internal/domain/order"
	orderuc "github.com/JBYERNAR/go-clean-architecture-example/internal/usecase/order"
)

type Runner struct {
	orders orderuc.UseCase
	out    io.Writer
}

func NewRunner(orders orderuc.UseCase, out io.Writer) *Runner {
	return &Runner{orders: orders, out: out}
}

func (r *Runner) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("command is required")
	}

	switch args[0] {
	case "create-order":
		return r.createOrder(ctx, args[1:])
	case "list-orders":
		return r.listOrders(ctx, args[1:])
	case "update-status":
		return r.updateStatus(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func (r *Runner) createOrder(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("create-order", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var name, phone, address string
	var price int64
	flags.StringVar(&name, "name", "", "client name")
	flags.StringVar(&phone, "phone", "", "client phone")
	flags.StringVar(&address, "address", "", "client address")
	flags.Int64Var(&price, "price", 0, "order price")

	if err := flags.Parse(args); err != nil {
		return err
	}

	order, err := r.orders.Create(ctx, orderuc.CreateOrder{
		ClientName: name,
		Phone:      phone,
		Address:    address,
		Price:      price,
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(r.out, "created order #%d status=%s\n", order.ID, order.Status)
	return err
}

func (r *Runner) listOrders(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("list-orders", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var limit, offset int
	flags.IntVar(&limit, "limit", 20, "page limit")
	flags.IntVar(&offset, "offset", 0, "page offset")

	if err := flags.Parse(args); err != nil {
		return err
	}

	orders, err := r.orders.List(ctx, orderuc.ListOrders{Limit: limit, Offset: offset})
	if err != nil {
		return err
	}
	if len(orders) == 0 {
		_, err = fmt.Fprintln(r.out, "no orders")
		return err
	}

	for _, order := range orders {
		if _, err := fmt.Fprintf(r.out, "#%d %s %d\n", order.ID, order.Status, order.Price); err != nil {
			return err
		}
	}

	return nil
}

func (r *Runner) updateStatus(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("update-status", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var id int64
	var status string
	flags.Int64Var(&id, "id", 0, "order id")
	flags.StringVar(&status, "status", "", "new status")

	if err := flags.Parse(args); err != nil {
		return err
	}

	order, err := r.orders.UpdateStatus(ctx, orderuc.UpdateOrderStatus{
		OrderID: id,
		Status:  domainorder.Status(strings.ToUpper(strings.TrimSpace(status))),
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(r.out, "updated order #%d status=%s\n", order.ID, order.Status)
	return err
}
