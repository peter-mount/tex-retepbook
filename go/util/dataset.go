package util

type DataSet[V any] struct {
	Id       string // Generated id
	Class    string
	Title    string   // Title
	Headers  []string // Column headers
	Template string   // Template name for content
	Data     V        // Underlying data, template specific
	Size     int      // Size of dataset
}

func NewDataSet[V any](data V, template, class, title string, headers ...string) *DataSet[V] {
	return &DataSet[V]{
		Id:       GenID(title),
		Class:    class,
		Title:    title,
		Headers:  headers,
		Template: template,
		Data:     data,
		Size:     Size(data),
	}
}
