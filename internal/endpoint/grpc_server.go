package endpoint

import (
	"context"
	"conv-pdf-service/internal/config"
	convPdf "conv-pdf-service/internal/proto"
	"fmt"
	"net"
	"os"
	"os/exec"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

type Server struct {
	cfg              *config.Config
	port             int
	TemporaryStorage string
	convPdf.UnimplementedConvertatingToPdfServer
}

func NewServer(port int, cfg *config.Config, TemporaryStorage string) *Server {
	return &Server{
		port:             port,
		cfg:              cfg,
		TemporaryStorage: TemporaryStorage,
	}
}

func (s *Server) Run() error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%v", s.port))
	if err != nil {
		logrus.Warn("ошибка запуска tcp слушателя: ", err)
		return err
	}
	logrus.Info("сервер запущен на: ", s.port)

	grpsServer := grpc.NewServer()

	convPdf.RegisterConvertatingToPdfServer(grpsServer, s)

	if err := grpsServer.Serve(lis); err != nil {
		logrus.Fatal("ошибка grpc: ", err)
		return err
	}

	return nil
}

func (s *Server) ConvertingToPdf(ctx context.Context, request *convPdf.ConvertatingToPdfRequest) (*convPdf.ConvertatingtoPdfResponse, error) {
	inputPath := request.GetDoneDocPath()

	if _, err := os.Stat(s.TemporaryStorage + inputPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("файл не найден: %s", inputPath)
	}

	sofficePath := `C:\Program Files\LibreOffice\program\soffice.exe`
	cmd := exec.Command(sofficePath, "--headless", "--convert-to", "pdf", "--outdir", s.TemporaryStorage, s.TemporaryStorage+inputPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ошибка конвертации: %v, вывод: %s", err, string(output))
	}

	fmt.Println("LibreOffice output:", string(output))
	return &convPdf.ConvertatingtoPdfResponse{DonePdfPath: string(output)}, nil
}
