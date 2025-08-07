package service

import (
	"reflect"
	"testing"

	"github.com/ruiborda/go-service-common/dto"
	"seace-matcher/src/dto/seace"
)

func TestSEACEService_Search(t *testing.T) {
	type args struct {
		request *seace.SearchRequest
	}
	tests := []struct {
		name string
		args args
		want *dto.Response[*seace.SearchResponse]
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &SEACEService{}
			if got := s.Search(tt.args.request); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Search() = %v, want %v", got, tt.want)
			}
		})
	}
}
