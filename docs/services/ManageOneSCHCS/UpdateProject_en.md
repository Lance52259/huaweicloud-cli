# UpdateProject

This API is used to modify resource space information.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/projects/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/projects/{{project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --project.attachment_id
    optional    string    body    Attachment ID that contains 0 to 36 characters.
  --project.contract_number
    optional    string    body    Project contract number that cannot contain < or >, which can contain 0 to 50 characters.
  --project.description
    optional    string    body    Indicates the resource space description, which can contain a maximum of 255 characters. Angle brackets (<>) are not allowed.
  --project.display_name
    optional    string    body    Indicates the resource space alias. Angle brackets (<>) are not allowed that contains 0 to 64 characters.
  --project.is_shared
    optional    boolean    body    Indicates whether the VPC can be shared. Value true indicates that it can be shared. Value false indicates that it cannot be shared.
  --project.is_support_hws_service
    optional    boolean    body    Indicates whether this resource space supports advanced services. If it does, set this parameter to true. Otherwise, set it to false.
  --project.name
    optional    string    body    Resource set name, which can contain 1 to 64 characters. It starts with the region_id value and contains only letters, digits, hyphens (-), underscores (_), and round brackets.
  --project.owner_id
    optional    string    body    owner ID that contains 0 to 32 characters.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "project": {
      "attachment_id": "value",
      "contract_number": "value",
      "description": "value",
      "display_name": "value",
      "is_shared": true,
      "is_support_hws_service": true,
      "name": "value",
      "owner_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
