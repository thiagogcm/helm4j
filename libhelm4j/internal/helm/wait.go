package helm

import (
	"cmp"
	"context"
	"time"

	"helm.sh/helm/v4/pkg/kube"
)

const defaultTimeout = 5 * time.Minute

// WaitOptions returns what the Helm CLI sets for each action with a wait. Helm's
// actions check the state of one resource at a time without it, which delays the
// end of a wait for many resources.
func WaitOptions() []kube.WaitOption {
	return []kube.WaitOption{kube.WithStatusComputeWorkers(8)}
}

// Timeout limits each wait of an operation. Its text form is like "30s".
type Timeout time.Duration

func (t *Timeout) UnmarshalText(text []byte) error {
	duration, err := time.ParseDuration(string(text))
	*t = Timeout(duration)
	return err
}

// OrDefault returns the limit, or five minutes without one. This is the default of
// the Helm CLI. Helm's actions have none.
func (t Timeout) OrDefault() time.Duration {
	return cmp.Or(time.Duration(t), defaultTimeout)
}

// KeepCleanup lets the cleanup of a failed operation run to its end after a
// cancellation. Helm ends an operation when a wait fails, and the waits that
// follow belong to its cleanup.
func (e *Env) KeepCleanup() {
	e.Config.KubeClient = cleanupClient{e.Config.KubeClient.(*kube.Client)}
}

type cleanupClient struct{ *kube.Client }

func (c cleanupClient) GetWaiter(strategy kube.WaitStrategy) (kube.Waiter, error) {
	return c.GetWaiterWithOptions(strategy)
}

func (c cleanupClient) GetWaiterWithOptions(strategy kube.WaitStrategy, opts ...kube.WaitOption) (kube.Waiter, error) {
	waiter, err := c.Client.GetWaiterWithOptions(strategy, opts...)
	if err != nil {
		return nil, err
	}
	return cleanupWaiter{waiter, c.Client}, nil
}

type cleanupWaiter struct {
	waiter kube.Waiter
	client *kube.Client
}

func (w cleanupWaiter) Wait(resources kube.ResourceList, timeout time.Duration) error {
	return w.ended(w.waiter.Wait(resources, timeout))
}

func (w cleanupWaiter) WaitWithJobs(resources kube.ResourceList, timeout time.Duration) error {
	return w.ended(w.waiter.WaitWithJobs(resources, timeout))
}

func (w cleanupWaiter) WaitForDelete(resources kube.ResourceList, timeout time.Duration) error {
	return w.ended(w.waiter.WaitForDelete(resources, timeout))
}

func (w cleanupWaiter) WatchUntilReady(resources kube.ResourceList, timeout time.Duration) error {
	return w.ended(w.waiter.WatchUntilReady(resources, timeout))
}

func (w cleanupWaiter) ended(err error) error {
	if err != nil {
		w.client.WaitContext = context.Background()
	}
	return err
}
