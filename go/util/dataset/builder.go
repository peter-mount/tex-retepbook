package dataset

type Builder interface {
	Template(s string) Builder
	Class(s string) Builder
	Title(s string) Builder
	Header(s string) Builder

	MergeSep(s string) Builder
	MergeCol(i int) Builder

	AddRow(r DataRow) Builder

	Build() *DataSet[DataTable]
}

type builder struct {
	template string
	class    string
	title    string
	headers  []string

	groupOn int

	mergeCols []int
	mergeSep  string

	// DataTable being built
	group DataGroup
	table DataTable
}

func New() Builder {
	return &builder{
		mergeSep: ", ",
	}
}

func (b *builder) Template(s string) Builder {
	b.template = s
	return b
}

func (b *builder) Class(s string) Builder {
	b.class = s
	return b
}

func (b *builder) Title(s string) Builder {
	b.title = s
	return b
}

func (b *builder) Header(s string) Builder {
	b.headers = append(b.headers, s)
	return b
}

func (b *builder) MergeSep(s string) Builder {
	b.mergeSep = s
	return b
}

func (b *builder) MergeCol(i int) Builder {
	b.mergeCols = append(b.mergeCols, i)
	return b
}
