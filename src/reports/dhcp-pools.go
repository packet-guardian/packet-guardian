package reports

import (
	"bytes"
	"net"
	"net/http"
	"sort"

	"github.com/lfkeitel/verbose/v4"
	dhcp "github.com/packet-guardian/dhcp-lib"
	"github.com/packet-guardian/packet-guardian/src/common"
	"github.com/packet-guardian/packet-guardian/src/models/stores"
)

func init() {
	RegisterReport("dhcp-stats", "DHCP Statistics", dhcpReport)
}

type poolSubnetSorter []*dhcp.PoolStat

func (l poolSubnetSorter) Len() int { return len(l) }
func (l poolSubnetSorter) Less(i, j int) bool {
	ipI, _, _ := net.ParseCIDR(l[i].Subnet)
	ipJ, _, _ := net.ParseCIDR(l[j].Subnet)
	return bytes.Compare([]byte(ipI), []byte(ipJ)) < 0
}
func (l poolSubnetSorter) Swap(i, j int) { l[i], l[j] = l[j], l[i] }

type dhcpReportNet struct {
	Reg, Unreg []*dhcp.PoolStat
}

func dhcpReport(e *common.Environment, w http.ResponseWriter, r *http.Request, stores stores.StoreCollection) error {
	dhcpConfig, err := dhcp.ParseFile(e.Config.DHCP.ConfigFile)
	if err != nil {
		e.Log.WithFields(verbose.Fields{
			"error":   err,
			"package": "reports:dhcp-pools",
		}).Error("Error loading DHCP configuration")
		return err
	}

	dhcpPkgConfig := &dhcp.ServerConfig{
		LeaseStore: stores.Leases,
	}

	handler := dhcp.NewDHCPServer(dhcpConfig, dhcpPkgConfig)
	handler.LoadLeases()
	stats := handler.GetPoolStats()

	networkStats := make(map[string]*dhcpReportNet)
	networkNames := make([]string, 0)

	for _, p := range stats {
		if _, exists := networkStats[p.NetworkName]; !exists {
			networkStats[p.NetworkName] = &dhcpReportNet{}
			networkNames = append(networkNames, p.NetworkName)
		}

		if p.Registered {
			if networkStats[p.NetworkName].Reg == nil {
				networkStats[p.NetworkName].Reg = make([]*dhcp.PoolStat, 0)
			}
			networkStats[p.NetworkName].Reg = append(networkStats[p.NetworkName].Reg, p)
		} else {
			if networkStats[p.NetworkName].Unreg == nil {
				networkStats[p.NetworkName].Unreg = make([]*dhcp.PoolStat, 0)
			}
			networkStats[p.NetworkName].Unreg = append(networkStats[p.NetworkName].Unreg, p)
		}
	}

	sort.Strings(networkNames)
	for range networkStats {
		sort.Stable(poolSubnetSorter(networkStats[networkNames[0]].Reg))
		sort.Stable(poolSubnetSorter(networkStats[networkNames[0]].Unreg))
	}

	unused := make(map[string]int)
	for _, s := range networkStats {
		for _, p := range s.Reg {
			unused[p.Start] = p.Total - p.Active - p.Abandoned
		}
		for _, p := range s.Unreg {
			unused[p.Start] = p.Total - p.Active - p.Abandoned
		}
	}

	data := map[string]interface{}{
		"netnames": networkNames,
		"stats":    networkStats,
		"unused":   unused,
	}

	e.Views.NewView("admin-report-dhcp", r).Render(w, data)
	return nil
}
