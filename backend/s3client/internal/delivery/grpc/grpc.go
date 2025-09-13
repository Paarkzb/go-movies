package grpc

import (
	"context"

	"google.golang.org/grpc"
	"movies-s3client.paarkz/internal/services"
	s3client_pb "movies-s3client.paarkz/protos/gen/s3client/protos"
)

type serverAPI struct {
	s3client_pb.UnimplementedS3ClientServer
	services *services.Services
}

func Register(gRPCServer *grpc.Server, services *services.Services) {
	s3client_pb.RegisterS3ClientServer(gRPCServer, &serverAPI{services: services})
}

func (s *serverAPI) GetMovieFiles(ctx context.Context, req *s3client_pb.GetMovieFilesRequest) (*s3client_pb.GetMovieFilesResponse, error) {
	id := req.GetId()

	paths, err := s.services.FilesService.GetPathsForMovie(int(id))
	if err != nil {
		return nil, err
	}

	var urls s3client_pb.MovieFiles
	urls.Id = id
	urls.Videos = make([]string, 0, 10)
	urls.Posters = make([]string, 0, 10)
	urls.Images = make([]string, 0, 10)
	urls.Backdrops = make([]string, 0, 10)
	urls.Trailers = make([]string, 0, 3)

	for _, path := range paths {
		switch path.Type {
		case "video":
			urls.Videos = append(urls.Videos, path.Url)
		case "poster":
			urls.Posters = append(urls.Posters, path.Url)
		case "image":
			urls.Images = append(urls.Images, path.Url)
		case "backdrop":
			urls.Backdrops = append(urls.Backdrops, path.Url)
		case "trailer":
			urls.Trailers = append(urls.Trailers, path.Url)
		default:
			return nil, err
		}
	}

	return &s3client_pb.GetMovieFilesResponse{
		Files: &urls,
	}, nil
}

func (s *serverAPI) GetMultipleMovieFiles(ctx context.Context, req *s3client_pb.GetMultipleMovieFilesRequest) (*s3client_pb.GetMultipleMovieFilesResponse, error) {
	ids := req.GetId()

	pathsMap, err := s.services.FilesService.GetPathsForMovies(ids)
	if err != nil {
		return nil, err
	}

	var fileUrls []*s3client_pb.MovieFiles
	for id, filePaths := range pathsMap {
		var urls s3client_pb.MovieFiles
		urls.Id = id
		urls.Videos = make([]string, 0, 10)
		urls.Posters = make([]string, 0, 10)
		urls.Images = make([]string, 0, 10)
		urls.Backdrops = make([]string, 0, 10)
		urls.Trailers = make([]string, 0, 3)

		for _, path := range filePaths {
			switch path.Type {
			case "video":
				urls.Videos = append(urls.Videos, path.Url)
			case "poster":
				urls.Posters = append(urls.Posters, path.Url)
			case "image":
				urls.Images = append(urls.Images, path.Url)
			case "backdrop":
				urls.Backdrops = append(urls.Backdrops, path.Url)
			case "trailer":
				urls.Trailers = append(urls.Trailers, path.Url)
			default:
				return nil, err
			}
		}

		fileUrls = append(fileUrls, &urls)
	}

	return &s3client_pb.GetMultipleMovieFilesResponse{
		Files: fileUrls,
	}, nil
}
