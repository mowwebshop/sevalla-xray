# Simple Dashboard

This version keeps the configuration intentionally small.

## Sevalla

Use `Dockerfile.dashboard` as the Dockerfile.

Set exactly one environment variable:

`ADMIN_PASSWORD=your-password`

The dashboard listens on port `8080`.

The dashboard uses a fixed WebSocket path `/ray` and an internal Xray port `10000`.

Open the application URL and sign in with username `admin` and the value of `ADMIN_PASSWORD`.

Create a config by entering a name. The dashboard generates the UUID automatically and reloads Xray with all created configs.

For persistence across redeploys, mount persistent storage at `/data` in Sevalla. Without it, configs are kept only for the lifetime of the container.
