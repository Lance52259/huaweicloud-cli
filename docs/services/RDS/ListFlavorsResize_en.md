# ListFlavorsResize

API for Querying the Specifications That Can Be Changed in the Database

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/flavors-resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Languages
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud RDS ListFlavorsResize --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor_groups": [
    {
      "compute_flavors": [
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.medium.2",
          "id": "400fd0df-0502-34f1-99be-ccf2a04241ae",
          "ram": "2",
          "vcpus": "1"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.large.2",
          "id": "b7adc282-7efb-37d3-9e34-afb8279b5436",
          "ram": "4",
          "vcpus": "2"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.large.4",
          "id": "42a4a62c-5fa8-3cd8-9856-51ebcca6e2a8",
          "ram": "8",
          "vcpus": "2"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.xlarge.2",
          "id": "9cbf4c9f-413b-3d07-bd4c-3b9432c0e662",
          "ram": "8",
          "vcpus": "4"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.xlarge.4",
          "id": "4937f920-ba42-37a8-a375-ab46ef030814",
          "ram": "16",
          "vcpus": "4"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.2xlarge.2",
          "id": "32a8aa95-72cc-34c7-873b-827e23f3ccec",
          "ram": "16",
          "vcpus": "8"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.2xlarge.4",
          "id": "98c033ca-a0f2-34be-8b27-c5dda5e6bee1",
          "ram": "32",
          "vcpus": "8"
        }
      ],
      "group_type": "general"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  " error_msg": "server error.",
  "error_code": "DBS. 200005"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
