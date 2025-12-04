package slicefilter

// bool - define to {T}ype equal to targer func
// error - signal to stop filter
type filterFunc[T any] func(v T) (bool, error)

type Filter[T any] struct {
	arr      []T
	stack    []filterFunc[T]
	stackIdx int
	arrIdx   int
}

func (f *Filter[T]) Add(fns ...filterFunc[T]) *Filter[T] {
	for i := range fns {
		if fns[i] == nil {
			continue
		}

		f.stack = append(f.stack, fns[i])
		f.stackIdx++
	}

	return f
}

func (f *Filter[T]) Exec() ([]T, error) {
	for f.stackIdx > 0 {
		f.stackIdx--
		arrIdx, err := f.exec(f.stack[f.stackIdx])
		if err != nil {
			return nil, err
		}

		f.arrIdx = arrIdx
	}

	dst := make([]T, f.arrIdx+1)

	for i := range f.arr {
		if i > f.arrIdx {
			break
		}

		dst[i] = f.arr[i]
	}

	return dst, nil
}

func (f *Filter[T]) exec(execFn func(v T) (bool, error)) (int, error) {
	l, r := 0, f.arrIdx

	for l < r {
		ok, err := execFn(f.arr[l])
		if err != nil {
			return -1, err
		}

		if !ok {
			f.arr[l], f.arr[r] = f.arr[r], f.arr[l]
			r--

			continue
		}

		l++
	}

	return r, nil
}

// Filter change the inner data after Exec
// if copy func define - in filter creates copy of inner slice
// otherwise filter used original data
func New[T any](arr []T, copy func(v T) T) *Filter[T] {
	innerArr := arr
	if copy != nil {
		innerArr = make([]T, len(arr))

		for i := range arr {
			innerArr[i] = copy(arr[i])
		}
	}
	return &Filter[T]{
		arr:    innerArr,
		arrIdx: len(innerArr) - 1,
	}
}
