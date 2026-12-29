package newrelic

import (
	"fmt"

	nr "github.com/wtfutil/wtf/modules/newrelic/client"
	"github.com/wtfutil/wtf/utils"
	"github.com/wtfutil/wtf/wtf"
)

func (widget *Widget) display() {
	widget.Redraw(widget.content)
}

// content only reads what Refresh has already loaded. It must not make any API calls, because it
// also runs on the tview event loop when the user switches between applications
func (widget *Widget) content() (string, string, bool) {
	client := widget.currentData()
	if client == nil {
		return widget.CommonSettings().Title, " NewRelic data unavailable ", false
	}

	data := client.data.Load()
	if data == nil {
		return widget.CommonSettings().Title, " Loading NewRelic data... ", false
	}

	appName := "error"
	if data.applicationErr == nil {
		appName = data.application.Name
	}

	var content string
	title := fmt.Sprintf("%s - [green]%s[white]", widget.CommonSettings().Title, appName)
	wrap := false
	if data.deploymentsErr != nil {
		wrap = true
		content = data.deploymentsErr.Error()
	} else {
		content = widget.contentFrom(data.deployments)
	}

	return title, content, wrap
}

func (widget *Widget) contentFrom(deploys []nr.ApplicationDeployment) string {
	str := fmt.Sprintf(
		" %s\n",
		fmt.Sprintf(
			"[%s]Latest Deploys[white]",
			widget.settings.Colors.Subheading,
		),
	)

	revisions := []string{}

	for _, deploy := range deploys {
		if (deploy.Revision != "") && utils.DoesNotInclude(revisions, deploy.Revision) {
			lineColor := "white"
			if wtf.IsToday(deploy.Timestamp) {
				lineColor = "lightblue"
			}

			revLen := 8
			if revLen > len(deploy.Revision) {
				revLen = len(deploy.Revision)
			}

			str += fmt.Sprintf(
				" [green]%s[%s] %s %-.16s[white]\n",
				deploy.Revision[0:revLen],
				lineColor,
				deploy.Timestamp.Format("Jan 02 15:04 MST"),
				utils.NameFromEmail(deploy.User),
			)

			revisions = append(revisions, deploy.Revision)

			if len(revisions) == widget.settings.deployCount {
				break
			}
		}
	}

	return str
}
