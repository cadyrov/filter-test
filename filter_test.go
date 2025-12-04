package slicefilter

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFilter(t *testing.T) {
	dst, err := New([]string{"a", "bc", "D"}, nil).Add(func(in string) (bool, error) {
		return true, nil
	}).Add(func(in string) (bool, error) {
		return len(in) < 2, nil
	}).Exec()

	assert.Equal(t, dst, []string{"a", "D"})
	assert.NoError(t, err)

	dst, err = New([]string{}, nil).Add(func(in string) (bool, error) {
		return true, nil
	}).Add(func(in string) (bool, error) {
		return len(in) < 2, nil
	}).Exec()

	assert.Equal(t, []string{}, dst)
	assert.NoError(t, err)

	dst, err = New([]string{"a", "bc", "D"}, nil).Add(func(in string) (bool, error) {
		return true, errors.New("err")
	}).Add(func(in string) (bool, error) {
		return len(in) < 2, nil
	}).Exec()

	assert.Nil(t, dst)
	assert.Error(t, err)
}

func BenchmarkFilter(b *testing.B) {
	for i := 0; i < b.N; i++ {
		New([]string{"a", "bc", "D"}, nil).Add(func(in string) (bool, error) {
			return true, nil
		}).Add(func(in string) (bool, error) {
			return len(in) < 2, nil
		}).Exec()
	}
}

func generateStrings(n int) []string {
	result := make([]string, n)
	for i := 0; i < n; i++ {
		if i%3 == 0 {
			result[i] = "a"
		} else if i%3 == 1 {
			result[i] = "bc"
		} else {
			result[i] = "def"
		}
	}
	return result
}

func BenchmarkFilter_Large_1K(b *testing.B) {
	data := generateStrings(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, nil).Add(func(in string) (bool, error) {
			return len(in) < 2, nil
		}).Exec()
	}
}

func BenchmarkFilter_Large_10K(b *testing.B) {
	data := generateStrings(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, nil).Add(func(in string) (bool, error) {
			return len(in) < 2, nil
		}).Exec()
	}
}

func BenchmarkFilter_Large_100K(b *testing.B) {
	data := generateStrings(100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, nil).Add(func(in string) (bool, error) {
			return len(in) < 2, nil
		}).Exec()
	}
}

func BenchmarkFilter_MultipleFilters(b *testing.B) {
	data := generateStrings(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, nil).
			Add(func(in string) (bool, error) {
				return len(in) > 0, nil
			}).
			Add(func(in string) (bool, error) {
				return len(in) < 3, nil
			}).
			Add(func(in string) (bool, error) {
				return in[0] == 'a', nil
			}).
			Exec()
	}
}

func BenchmarkFilter_WithCopy(b *testing.B) {
	data := generateStrings(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, func(s string) string {
			return s
		}).Add(func(in string) (bool, error) {
			return len(in) < 2, nil
		}).Exec()
	}
}

func BenchmarkFilter_WithoutCopy(b *testing.B) {
	data := generateStrings(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		New(data, nil).Add(func(in string) (bool, error) {
			return len(in) < 2, nil
		}).Exec()
	}
}

func BenchmarkBaseline_SimpleLoop(b *testing.B) {
	data := generateStrings(10000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := make([]string, 0, len(data))
		for _, v := range data {
			if len(v) < 2 {
				result = append(result, v)
			}
		}
		_ = result
	}
}
