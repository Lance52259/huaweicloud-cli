# CreateCloudConnectionVpcAttachment

This API is used to create a VPC attachment for a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/vpc-attachments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --vpc_attachment
    required    object    body    -
  --vpc_attachment.cloud_connection_region_id
    required    string    body    Region ID of the cloud connection.
  --vpc_attachment.cloud_connection_site_code
    required    string    body    Cloud connection site.
  --vpc_attachment.name
    required    string    body    Instance name.
  --vpc_attachment.vpc_id
    required    string    body    VPC ID.
  --vpc_attachment.vpc_project_id
    required    string    body    Project ID of the VPC.
  --vpc_attachment.vpc_virsubnet_id
    required    string    body    VPC subnet ID.
  --vpc_attachment.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCloudConnectionVpcAttachment/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCloudConnectionVpcAttachment/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vpc_attachment": {
      "cloud_connection_region_id": "value",
      "cloud_connection_site_code": "value",
      "description": "value",
      "name": "value",
      "vpc_id": "value",
      "vpc_project_id": "value",
      "vpc_virsubnet_id": "value"
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCloudConnectionVpcAttachment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
  "vpc_attachment": {
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "cloud_connection_region_id": "cn-north-4",
    "cloud_connection_site_code": "cn-north-4",
    "created_at": "2024-06-05T07:08:09.479Z",
    "description": "description",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z",
    "vpc_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "vpc_project_id": "32f7402e18154ce5861c9989df956394",
    "vpc_virsubnet_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
