# Docker Commands Cheatsheet

## Images
```bash
docker build -t myimage .       # Build image
docker images                   # List images
docker rmi <image>              # Remove image
```

## Containers
```bash
docker run -it <image> bash     # Run container with shell
docker ps                       # Running containers
docker ps -a                    # All containers
docker stop <container>         # Stop container
docker rm <container>           # Remove container
docker exec -it <container> sh  # Open shell in container
```

## Volumes
```bash
docker volume ls
docker volume rm <volume>
```

## Networks
```bash
docker network ls
docker network create mynet
docker network rm mynet
```

## System
```bash
docker system df                # Show disk usage
docker system prune             # Remove unused data
```

## Logs
```bash
docker logs <container>
```

## Compose
```bash
docker-compose up -d
docker-compose down
docker-compose logs -f
```
