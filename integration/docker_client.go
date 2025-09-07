package integration

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
)

// DockerTestClient is a test client for Docker operations
type DockerTestClient struct {
	cli *client.Client
}

// NewDockerTestClient creates a new Docker test client
func NewDockerTestClient() *DockerTestClient {
	// Create a new Docker client
	cli, err := client.NewClientWithOpts(client.FromEnv)
	if err != nil {
		panic(err)
	}

	return &DockerTestClient{
		cli: cli,
	}
}

// CreateContainer creates a new container
func (c *DockerTestClient) CreateContainer(image string, name string, command []string) (string, error) {
	// Create a container
	ctx := context.Background()
	resp, err := c.cli.ContainerCreate(ctx, &container.Config{
		Image: image,
		Cmd:   command,
		Tty:   false,
	}, nil, nil, nil, name)
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// CreateContainerWithVolumes creates a new container with volume mounts
func (c *DockerTestClient) CreateContainerWithVolumes(image string, name string, command []string, volumes map[string]string) (string, error) {
	// Create volume mounts
	var mounts []mount.Mount
	for hostPath, containerPath := range volumes {
		mounts = append(mounts, mount.Mount{
			Type:   mount.TypeBind,
			Source: hostPath,
			Target: containerPath,
		})
	}

	// Create a container
	ctx := context.Background()
	resp, err := c.cli.ContainerCreate(ctx, &container.Config{
		Image: image,
		Cmd:   command,
		Tty:   false,
	}, &container.HostConfig{
		Mounts: mounts,
	}, nil, nil, name)
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// CreateContainerWithEnv creates a new container with environment variables
func (c *DockerTestClient) CreateContainerWithEnv(image string, name string, command []string, envVars map[string]string) (string, error) {
	// Create environment variables
	var env []string
	for key, value := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}

	// Create a container
	ctx := context.Background()
	resp, err := c.cli.ContainerCreate(ctx, &container.Config{
		Image: image,
		Cmd:   command,
		Env:   env,
		Tty:   false,
	}, nil, nil, nil, name)
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// CreateContainerWithResources creates a new container with resource limits
func (c *DockerTestClient) CreateContainerWithResources(image string, name string, command []string, resourceLimits map[string]string) (string, error) {
	// Create resource limits
	resources := container.Resources{}

	// Create a container
	ctx := context.Background()
	resp, err := c.cli.ContainerCreate(ctx, &container.Config{
		Image: image,
		Cmd:   command,
		Tty:   false,
	}, &container.HostConfig{
		Resources: resources,
	}, nil, nil, name)
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// CreateContainerWithNetwork creates a new container with a custom network
func (c *DockerTestClient) CreateContainerWithNetwork(image string, name string, command []string, networkName string) (string, error) {
	// Create a container
	ctx := context.Background()
	resp, err := c.cli.ContainerCreate(ctx, &container.Config{
		Image: image,
		Cmd:   command,
		Tty:   false,
	}, nil, &network.NetworkingConfig{
		EndpointsConfig: map[string]*network.EndpointSettings{
			networkName: {},
		},
	}, nil, name)
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// CreateContainerWithVolume creates a new container with a custom volume
func (c *DockerTestClient) CreateContainerWithVolume(image string, name string, command []string, volumeName string, volumePath string) (string, error) {
	// Create a container
	ctx := context.Background()
	resp, err := c.cli.ContainerCreate(ctx, &container.Config{
		Image: image,
		Cmd:   command,
		Tty:   false,
	}, &container.HostConfig{
		Mounts: []mount.Mount{
			{
				Type:   mount.TypeVolume,
				Source: volumeName,
				Target: volumePath,
			},
		},
	}, nil, nil, name)
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// StartContainer starts a container
func (c *DockerTestClient) StartContainer(containerID string) error {
	// Start the container
	ctx := context.Background()
	return c.cli.ContainerStart(ctx, containerID, container.StartOptions{})
}

// StopContainer stops a container
func (c *DockerTestClient) StopContainer(containerID string) error {
	// Stop the container
	ctx := context.Background()
	return c.cli.ContainerStop(ctx, containerID, container.StopOptions{})
}

// WaitContainer waits for a container to finish
func (c *DockerTestClient) WaitContainer(containerID string) error {
	// Wait for the container to finish
	ctx := context.Background()
	statusCh, errCh := c.cli.ContainerWait(ctx, containerID, container.WaitConditionNotRunning)
	select {
	case err := <-errCh:
		return err
	case <-statusCh:
		return nil
	}
}

// RemoveContainer removes a container
func (c *DockerTestClient) RemoveContainer(containerID string) error {
	// Remove the container
	ctx := context.Background()
	return c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{})
}

// GetContainerLogs gets the logs of a container
func (c *DockerTestClient) GetContainerLogs(containerID string) (string, error) {
	// Get the container logs
	ctx := context.Background()
	out, err := c.cli.ContainerLogs(ctx, containerID, container.LogsOptions{ShowStdout: true, ShowStderr: true})
	if err != nil {
		return "", err
	}
	defer out.Close()

	// Read the logs
	content, err := io.ReadAll(out)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// PullImage pulls an image
func (c *DockerTestClient) PullImage(image string) error {
	// Pull the image
	ctx := context.Background()
	out, err := c.cli.ImagePull(ctx, image, types.ImagePullOptions{})
	if err != nil {
		return err
	}
	defer out.Close()

	// Read the output
	_, err = io.Copy(os.Stdout, out)
	return err
}

// BuildImage builds an image
func (c *DockerTestClient) BuildImage(dockerfilePath string, imageName string) (string, error) {
	// Build the image
	ctx := context.Background()
	resp, err := c.cli.ImageBuild(ctx, nil, types.ImageBuildOptions{
		Dockerfile: dockerfilePath,
		Tags:       []string{imageName},
	})
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Read the output
	_, err = io.Copy(os.Stdout, resp.Body)
	if err != nil {
		return "", err
	}

	return imageName, nil
}

// ImageExists checks if an image exists
func (c *DockerTestClient) ImageExists(image string) (bool, error) {
	// List images
	ctx := context.Background()
	images, err := c.cli.ImageList(ctx, types.ImageListOptions{
		Filters: filters.NewArgs(filters.KeyValuePair{
			Key:   "reference",
			Value: image,
		}),
	})
	if err != nil {
		return false, err
	}

	return len(images) > 0, nil
}

// ListImages lists images
func (c *DockerTestClient) ListImages() ([]string, error) {
	// List images
	ctx := context.Background()
	images, err := c.cli.ImageList(ctx, types.ImageListOptions{})
	if err != nil {
		return nil, err
	}

	// Extract image names
	var imageNames []string
	for _, image := range images {
		if len(image.RepoTags) > 0 {
			imageNames = append(imageNames, image.RepoTags[0])
		}
	}

	return imageNames, nil
}

// RemoveImage removes an image
func (c *DockerTestClient) RemoveImage(image string) error {
	// Remove the image
	ctx := context.Background()
	_, err := c.cli.ImageRemove(ctx, image, types.ImageRemoveOptions{})
	return err
}

// CreateNetwork creates a network
func (c *DockerTestClient) CreateNetwork(networkName string) (string, error) {
	// Create the network
	ctx := context.Background()
	resp, err := c.cli.NetworkCreate(ctx, networkName, types.NetworkCreate{})
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// NetworkExists checks if a network exists
func (c *DockerTestClient) NetworkExists(networkName string) (bool, error) {
	// List networks
	ctx := context.Background()
	networks, err := c.cli.NetworkList(ctx, types.NetworkListOptions{
		Filters: filters.NewArgs(filters.KeyValuePair{
			Key:   "name",
			Value: networkName,
		}),
	})
	if err != nil {
		return false, err
	}

	return len(networks) > 0, nil
}

// RemoveNetwork removes a network
func (c *DockerTestClient) RemoveNetwork(networkName string) error {
	// Remove the network
	ctx := context.Background()
	return c.cli.NetworkRemove(ctx, networkName)
}

// CreateVolume creates a volume
func (c *DockerTestClient) CreateVolume(volumeName string) (string, error) {
	// Create the volume
	ctx := context.Background()
	resp, err := c.cli.VolumeCreate(ctx, types.VolumeCreateRequest{
		Name: volumeName,
	})
	if err != nil {
		return "", err
	}

	return resp.Name, nil
}

// VolumeExists checks if a volume exists
func (c *DockerTestClient) VolumeExists(volumeName string) (bool, error) {
	// List volumes
	ctx := context.Background()
	volumes, err := c.cli.VolumeList(ctx, types.VolumeListOptions{
		Filters: filters.NewArgs(filters.KeyValuePair{
			Key:   "name",
			Value: volumeName,
		}),
	})
	if err != nil {
		return false, err
	}

	return len(volumes.Volumes) > 0, nil
}

// RemoveVolume removes a volume
func (c *DockerTestClient) RemoveVolume(volumeName string) error {
	// Remove the volume
	ctx := context.Background()
	return c.cli.VolumeRemove(ctx, volumeName, false)
}

// CreateFile creates a file with the given content
func (c *DockerTestClient) CreateFile(filePath string, content string) error {
	// Create the file
	return os.WriteFile(filePath, []byte(content), 0644)
}

// RemoveFile removes a file
func (c *DockerTestClient) RemoveFile(filePath string) error {
	// Remove the file
	return os.Remove(filePath)
}