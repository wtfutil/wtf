package newrelic

import (
	"sync/atomic"

	nr "github.com/wtfutil/wtf/modules/newrelic/client"
)

type Client2 struct {
	applicationId int
	nrClient      *nr.Client

	// data holds the results of the last refresh. It's written by the goroutine that refreshes the
	// widget and read by the one that draws it, so the results are always swapped as a whole
	data atomic.Pointer[applicationData]
}

// applicationData is everything the widget displays about one application
type applicationData struct {
	application    *nr.Application
	applicationErr error

	deployments    []nr.ApplicationDeployment
	deploymentsErr error
}

func NewClient(apiKey string, applicationId int) *Client2 {
	return &Client2{
		applicationId: applicationId,
		nrClient:      nr.NewClient(apiKey),
	}

}

func (client *Client2) Application() (*nr.Application, error) {

	application, err := client.nrClient.GetApplication(client.applicationId)
	if err != nil {
		return nil, err
	}

	return application, nil
}

func (client *Client2) Deployments() ([]nr.ApplicationDeployment, error) {

	opts := &nr.ApplicationDeploymentOptions{Page: 1}
	deployments, err := client.nrClient.GetApplicationDeployments(client.applicationId, opts)
	if err != nil {
		return nil, err
	}

	return deployments, nil
}

// Refresh loads the application and its deployments from the New Relic API and stores them for display
func (client *Client2) Refresh() {
	data := &applicationData{}
	data.application, data.applicationErr = client.Application()
	data.deployments, data.deploymentsErr = client.Deployments()

	client.data.Store(data)
}
