package appointments

import (
	"context"
	"database/sql"
	"errors"

	"connectrpc.com/connect"
	db "github.com/MaraSystems/timesense/db/sqlc"
	"github.com/MaraSystems/timesense/interceptors"
	timesensev1 "github.com/MaraSystems/timesense/pb/timesense/v1"
	"github.com/MaraSystems/timesense/utils"
)

// DeleteAppointmentService handles the DeleteAppointment RPC request.
// It validates ownership and deletes the appointment from the database.
func (h *Handler) DeleteAppointmentService(ctx context.Context, req *timesensev1.DeleteAppointmentRequest) (*timesensev1.DeleteAppointmentResponse, error) {
	user, ok := ctx.Value(interceptors.AuthKey).(*db.User)
	if !ok {
		return nil, connect.NewError(
			connect.CodeUnauthenticated,
			interceptors.ErrUnAuthenticated,
		)
	}

	appointment, err := GetCachedAppointmentService(ctx, h.store, h.cache, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	if appointment.BookerID != user.ID {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("not authorized to delete this appointment"))
	}

	err = h.store.DeleteAppointment(ctx, req.GetId())
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAppointmentDoesNotExist
		}
		return nil, utils.InternalError(err)
	}

	return &timesensev1.DeleteAppointmentResponse{
		Success: true,
		Message: "Appointment deleted successfully",
	}, nil
}
