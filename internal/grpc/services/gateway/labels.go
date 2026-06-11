package gateway

import (
	"context"

	labels "github.com/cs3org/go-cs3apis/cs3/labels/v1beta1"
	"google.golang.org/grpc/codes"
	gstatus "google.golang.org/grpc/status"
)

func (s *svc) AddLabel(ctx context.Context, req *labels.AddLabelRequest) (*labels.AddLabelResponse, error) {
	return nil, gstatus.Errorf(codes.Unimplemented, "AddLabel not yet implemented")
}

func (s *svc) RemoveLabel(ctx context.Context, req *labels.RemoveLabelRequest) (*labels.RemoveLabelResponse, error) {
	return nil, gstatus.Errorf(codes.Unimplemented, "RemoveLabel not yet implemented")
}

func (s *svc) ListLabels(ctx context.Context, req *labels.ListLabelsRequest) (*labels.ListLabelsResponse, error) {
	return nil, gstatus.Errorf(codes.Unimplemented, "ListLabels not yet implemented")
}

func (s *svc) ListResourcesForLabel(ctx context.Context, req *labels.ListResourcesForLabelRequest) (*labels.ListResourcesForLabelResponse, error) {
	return nil, gstatus.Errorf(codes.Unimplemented, "ListResourcesForLabel not yet implemented")
}
