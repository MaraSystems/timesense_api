package appointments

import (
	"context"
	"database/sql"
	"fmt"

	db "github.com/MaraSystems/timesense/db/sqlc"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var ErrAppointmentDoesNotExist = status.Errorf(codes.Internal, "appointment does not exist")

func ToPBRecurrence(r db.RecurrenceType) timesensev1.Recurrence {
	switch r {
	case db.RecurrenceTypeWeekly:
		return timesensev1.Recurrence_RECURRENCE_WEEKLY
	case db.RecurrenceTypeMonthly:
		return timesensev1.Recurrence_RECURRENCE_MONTHLY
	default:
		return timesensev1.Recurrence_RECURRENCE_UNSPECIFIED
	}
}

func PBResponse(appointment db.Appointment) *timesensev1.Appointment {
	return &timesensev1.Appointment{
		Id:         appointment.ID,
		CalendarId: appointment.CalendarID,
		BookerId:   appointment.BookerID,
		Title:      appointment.Title,
		LiveAt:     timestamppb.New(appointment.LiveAt),
		ExpireAt:   timestamppb.New(appointment.ExpireAt),
		StartTime:  appointment.StartTime,
		StopTime:   appointment.StopTime,
		Days:       &timesensev1.Days{Values: appointment.Days},
		Months:     &timesensev1.Months{Values: appointment.Months},
		Recurrence: ToPBRecurrence(appointment.Recurrence),
		CreatedAt:  timestamppb.New(appointment.CreatedAt.Time),
		UpdatedAt:  timestamppb.New(appointment.UpdatedAt.Time),
	}
}

func GetCachedAppointmentService(ctx context.Context, store db.Store, cache *redis.Client, id int64) (*db.Appointment, error) {
	data := &db.Appointment{}
	key := fmt.Sprintf("appointments:%d", id)
	loader := func() (any, error) {
		return store.GetAppointment(ctx, id)
	}

	if err := utils.LazyLoad(ctx, cache, key, data, loader); err != nil {
		return nil, err
	}

	return data, nil
}

func (h *Handler) GetAppointmentService(ctx context.Context, req *timesensev1.GetAppointmentRequest) (*timesensev1.GetAppointmentResponse, error) {
	appointment, err := GetCachedAppointmentService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &timesensev1.GetAppointmentResponse{
		Success: true,
		Message: "Appointment retrieved successfully",
		Data:    PBResponse(*appointment),
	}, nil
}
