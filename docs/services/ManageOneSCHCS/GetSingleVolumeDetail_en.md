# GetSingleVolumeDetail

Query the details of a single EVS disk.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcevs/volumes/{{volume_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --volume_id
    required    string    path    Indicates the ID of an EVS disk.
  --cloud_infra_id
    required    string    query    Indicates a Cloud Resource Pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS GetSingleVolumeDetail --cli-profile=profileName --volume_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachments": [
    {
      "server_id": "111111",
      "server_name": "ecs-001",
      "server_status": "running"
    }
  ],
  "az_id": "4616189618054758401",
  "az_name": "az01",
  "config_type": "1",
  "data_type": 1,
  "id": "cdfec13e-93e7-470f-98f7-330e9aecb2e2",
  "indep_disk": false,
  "media_type": "SAN-SSD",
  "name": "0000",
  "project_id": "1111111111111",
  "size": 1,
  "status": "USE",
  "type": "normal",
  "used_size": 0.5,
  "user_id": "25217807164b4bdcb32f129d73dd2e72",
  "user_name": "user01"
}
```

## Common Error Codes

No built-in error code data for this service.
