# AddSite

API for adding site information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/sites`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --site_configs.[N].access_config.access_mode
    required    string    body    Access mode.
    - **INTERNET**: access through the Internet
    - **DEDICATED**: access through Direct Connect
    - **BOTH**: both access modes supported
  --site_configs.[N].access_config.dedicated_cidrs
    optional    string    body    CIDR blocks in Direct Connect network access. Multiple CIDR blocks are separated by semicolons (;). A maximum of 5 CIDR blocks are allowed.
  --site_configs.[N].availability_zone
    optional    string    body    AZ used for subscribing to service resources.
  --site_configs.[N].network_config.subnet_ids.[N]
    optional    array<string>    body    Network ID of the specified service subnet.
  --site_configs.[N].network_config.vpc_id
    optional    string    body    VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace AddSite --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace AddSite --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "site_configs": [
      {
        "access_config": {
          "access_mode": "INTERNET",
          "dedicated_cidrs": "192.168.0.0/24;10.0.0.0/16"
        },
        "availability_zone": "string",
        "network_config": {
          "subnet_ids": [
            {}
          ],
          "vpc_id": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace AddSite --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for initializing a site.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "040504q59-3527-4bw4-955b-c586fw22e11q633"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
