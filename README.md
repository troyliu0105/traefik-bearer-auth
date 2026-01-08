# Traefik Bearer Auth Plugin

A Traefik v3.x middleware plugin for Bearer token authentication.

## Overview

This plugin validates Bearer tokens in HTTP request headers. It checks if the `Authorization` header contains a valid Bearer token that matches the configured token.

## Error Handling

- **401 Unauthorized**: Returned when the `Authorization` header is missing
- **403 Forbidden**: Returned when the `Authorization` header is present but the token is invalid or malformed

## Configuration

### Static Configuration (traefik.yml)

Add the plugin to your Traefik static configuration:

```yaml
experimental:
  plugins:
    traefik-bearer-auth:
      moduleName: github.com/troy/traefik-bearer-auth
      version: v0.1.0
```

### Dynamic Configuration

Configure the middleware in your dynamic configuration:

```yaml
http:
  middlewares:
    auth-demo:
      plugin:
        traefik-bearer-auth:
          token: "abcde"
```

## Usage Example

In your router configuration:

```yaml
http:
  routers:
    my-router:
      rule: "Host(`example.com`)"
      service: my-service
      middlewares:
        - auth-demo
```

With this configuration, requests to `example.com` must include the header:

```
Authorization: Bearer abcde
```

## Development and Testing

### Running Tests

```bash
# Run all tests
go test -v

# Run tests with coverage
go test -cover

# Run tests with race detection
go test -race
```

### Building

This is a Yaegi plugin for Traefik v3.x, so it doesn't need to be compiled:

```bash
go build
```

## Publishing to Traefik Plugin Directory

1. **Create a GitHub Repository**: Publish this code to a public GitHub repository.

2. **Update Module Path**: Change the module path in `go.mod` to match your GitHub repository:
   ```
   module github.com/yourusername/traefik-bearer-auth
   ```

3. **Update Documentation URL**: Update the `documentation` field in `.traefik.yml` to point to your repository.

4. **Submit to Plugin Directory**: Submit your plugin to the [Traefik Plugin Directory](https://plugins.traefik.io/) by creating a pull request.

## Plugin Metadata

The `.traefik.yml` file contains plugin metadata required for the Traefik Plugin Directory:

- `displayName`: Human-readable plugin name
- `type`: Plugin type (middleware)
- `import`: Go module import path
- `summary`: Brief description
- `documentation`: Link to documentation
- `testData`: Sample configuration for testing

## Requirements

- Traefik v3.x
- Plugin support enabled in Traefik configuration

## License

This project is licensed under the MIT License.
