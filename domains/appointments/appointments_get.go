package appointments

import (
	"context"
	"database/sql"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"github.com/MaraSystems/timesense/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var ErrAppointmentDoesNotExist = status.Errorf(codes.Internal, "appointment does not exist")

func toPBRecurrence(r db.RecurrenceType) pb.Recurrence {
	switch r {
	case db.RecurrenceTypeWeekly:
		return pb.Recurrence_WEEKLY
	case db.RecurrenceTypeMonthly:
		return pb.Recurrence_MONTHLY
	default:
		return pb.Recurrence_NONE
	}
}

func PBResponse(appointment db.Appointment) *pb.Appointment {
	return &pb.Appointment{
		Id:         appointment.ID,
		CalendarId: appointment.CalendarID,
		BookerId:   appointment.BookerID,
		Title:      appointment.Title,
		LiveAt:     timestamppb.New(appointment.LiveAt),
		ExpireAt:   timestamppb.New(appointment.ExpireAt),
		StartTime:  appointment.StartTime,
		StopTime:   appointment.StopTime,
		Days:       &pb.Days{Values: appointment.Days},
		Months:     &pb.Months{Values: appointment.Months},
		Recurrence: toPBRecurrence(appointment.Recurrence),
		CreatedAt:  timestamppb.New(appointment.CreatedAt.Time),
		UpdatedAt:  timestamppb.New(appointment.UpdatedAt.Time),
	}
}

func (h *Handler) GetCachedAppointmentService(ctx context.Context, id int64) (*db.Appointment, error) {
	data := &db.Appointment{}
	key := fmt.Sprintf("appointments:%d", id)
	loader := func() (any, error) {
		return h.store.GetAppointment(ctx, id)
	}

	if err := utils.LazyLoad(ctx, h.cache, key, data, loader); err != nil {
		return nil, err
	}

	return data, nil
}

func (h *Handler) GetAppointmentService(ctx context.Context, req *pb.GetAppointmentRequest) (*pb.GetAppointmentResponse, error) {
	appointment, err := h.GetCachedAppointmentService(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.GetAppointmentResponse{
		Success: true,
		Message: "Appointment retrieved successfully",
		Data:    PBResponse(*appointment),
	}, nil
}
