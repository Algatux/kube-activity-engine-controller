package states

type Condition string

const (
	Initialization Condition = "Initialization"
	Progressing    Condition = "Progressing"
	Completed      Condition = "Completed"
	Failed         Condition = "Failed"
)

func (c Condition) String() string {
	return string(c)
}

type ActivityWorkerState string

const (
	READY     ActivityWorkerState = "READY"
	RUNNING   ActivityWorkerState = "RUNNING"
	COMPLETED ActivityWorkerState = "COMPLETED"
	FAILED    ActivityWorkerState = "FAILED"
)
