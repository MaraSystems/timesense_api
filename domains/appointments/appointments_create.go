package appointments

import (
	"context"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toDBRecurrence(r pb.Recurrence) db.RecurrenceType {
	switch r {
	case pb.Recurrence_WEEKLY:
		return db.RecurrenceTypeWeekly
	case pb.Recurrence_MONTHLY:
		return db.RecurrenceTypeMonthly
	default:
		return db.RecurrenceTypeNone
	}
}

func (h *Handler) CreateAppointmentService(ctx context.Context, req *pb.CreateAppointmentRequest) (*pb.CreateAppointmentResponse, error) {
	arg := db.CreateAppointmentParams{
		CalendarID: req.CalendarId,
		BookerID:   req.BookerId,
		Title:      req.Title,
		StartTime:  req.StartTime,
		StopTime:   req.StopTime,
		Days:       req.Days.GetValues(),
		Months:     req.Months.GetValues(),
		Recurrence: toDBRecurrence(req.Recurrence),
		LiveAt:     req.LiveAt.AsTime(),
		ExpireAt:   req.ExpireAt.AsTime(),
	}

	appointment, err := h.store.CreateAppointment(ctx, arg)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.CreateAppointmentResponse{
		Success: true,
		Message: "Appointment created successfully",
		Data:    PBResponse(appointment),
	}, nil
}
