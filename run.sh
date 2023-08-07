echo "Building docker image...."
docker image build -f Dockerfile -t groupie-tracker-docker . 

echo "Running container...."
docker container run -p 8080:8080 --detach --name groupie-tracker groupie-tracker-docker