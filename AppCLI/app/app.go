package app

import (
	"fmt"
	"log"
	"net"

	"github.com/urfave/cli"
)

func Generate() *cli.App {
	app := cli.NewApp()
	app.Name = "Command Line Application"
	app.Usage = "Lookup for IP address and Server name in internat"

	flags := []cli.Flag{
		cli.StringFlag{
			Name:  "host",
			Value: "devbook.app",
		},
	}

	app.Commands = []cli.Command{
		{
			Name:   "ip",
			Usage:  "Search for IPs address in internet",
			Flags:  flags,
			Action: lookupIps,
		},
		{
			Name:   "server",
			Usage:  "Search for server names",
			Flags:  flags,
			Action: lookupServers,
		},
	}
	return app

}

func lookupIps(c *cli.Context) {
	host := c.String("host")
	ips, erro := net.LookupIP(host)

	if erro != nil {
		log.Fatal(erro)
	}

	for _, ip := range ips {
		fmt.Println(ip)
	}
}

func lookupServers(c *cli.Context) {
	host := c.String("host")
	servers, erro := net.LookupNS(host)

	if erro != nil {
		log.Fatal(erro)
	}

	for _, server := range servers {
		fmt.Println(server.Host)
	}

}
