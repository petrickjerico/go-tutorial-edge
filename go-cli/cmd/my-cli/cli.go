package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {

	myFlags := []cli.Flag{
		&cli.StringFlag{
			Name:  "host",
			Value: "tutorialedge.net",
		},
	}

	cmd := &cli.Command{
		Name:  "cli",
		Usage: "Lets you query IPs, CNAMEs, MX records and Name Servers!",
		Commands: []*cli.Command{
			{
				Name:  "ns",
				Usage: "Looks Up the NameServers for a Particular Host",
				Flags: myFlags,
				// the action, or code that will be executed when
				// we execute our `ns` command
				Action: func(ctx context.Context, c *cli.Command) error {
					// a simple lookup function
					ns, err := net.LookupNS(c.String("host"))
					if err != nil {
						return err
					}
					// we log the results to our console
					// using a trusty fmt.Println statement
					for _, nameserver := range ns {
						fmt.Println(nameserver.Host)
					}
					return nil
				},
			},
			{
				Name:  "ip",
				Usage: "Looks up the IP addresses for a particular host",
				Flags: myFlags,
				Action: func(ctx context.Context, c *cli.Command) error {
					ip, err := net.LookupIP(c.String("host"))
					if err != nil {
						fmt.Println(err)
					}
					for _, addr := range ip {
						fmt.Println(addr)
					}
					return nil
				},
			},
			{
				Name:  "cname",
				Usage: "Looks up the CNAME for a particular host",
				Flags: myFlags,
				Action: func(ctx context.Context, c *cli.Command) error {
					cname, err := net.LookupCNAME(c.String("host"))
					if err != nil {
						fmt.Println(err)
					}
					fmt.Println(cname)
					return nil
				},
			},
			{
				Name:  "mx",
				Usage: "Looks up the MX records for a particular host",
				Flags: myFlags,
				Action: func(ctx context.Context, c *cli.Command) error {
					mx, err := net.LookupMX(c.String("host"))
					if err != nil {
						fmt.Println(err)
					}
					for _, record := range mx {
						fmt.Println(record.Host, record.Pref)
					}
					return nil
				},
			},
		},
	}

	err := cmd.Run(context.Background(), os.Args)
	if err != nil {
		log.Fatal(err)
	}
}
