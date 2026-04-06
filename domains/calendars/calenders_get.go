package calendars

import (
	"context"
	"database/sql"

	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func PBResponse(calendar db.Calendar) *pb.Calendar {
	return &pb.Calendar{
		Id:           calendar.ID,
		OwnerId:      calendar.OwnerID,
		Title:        calendar.Title,
		SlotDuration: calendar.SlotDuration,
		LiveAt:       &timestamppb.Timestamp{Seconds: calendar.LiveAt.Unix()},
		ExpireAt:     &timestamppb.Timestamp{Seconds: calendar.ExpireAt.Unix()},
		StartTime:    calendar.StartTime,
		StopTime:     calendar.StopTime,
		WeekDays:     &pb.WeekDays{Values: calendar.WeekDays},
	}
}

var ErrCalenderDoesNotExist = status.Errorf(codes.Internal, "calender does not exist")

func (h *Handler) GetCalenderService(ctx context.Context, req *pb.GetCalendarRequest) (*pb.GetCalendarResponse, error) {
	calender, err := h.store.GetCalendar(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCalenderDoesNotExist
		}
		return nil, status.Errorf(codes.Internal, "internal server error: %s", err)
	}

	return &pb.GetCalendarResponse{
		Success: true,
		Message: "Calender retrieved successfully",
		Data:    PBResponse(calender),
	}, nil
}
