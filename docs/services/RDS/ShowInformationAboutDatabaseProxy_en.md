# ShowInformationAboutDatabaseProxy

This API is used to query information about database proxy of a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud RDS ShowInformationAboutDatabaseProxy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "master_instance": {
    "available_zones": [
      {
        "code": "az1xahz",
        "description": "AZ 1"
      }
    ],
    "cpu_num": 8,
    "id": "49fcbb94435c4d89930e91dcf5884909in03",
    "name": "proxy-hwt-0922-3",
    "status": "normal",
    "weight": 0
  },
  "proxy": {
    " delay_threshold_in_kilobytes ": 30,
    "address": "192.168.0.60",
    "cpu": "4",
    "eip": null,
    "elb_vip": null,
    "mem": "8",
    "mode": "Ha",
    "node_num": 2,
    "nodes": [
      {
        "az_code": "az1xahz",
        "frozen_flag": 0,
        "id": "4fb00607cffd42dc9583ca09863df93cpn03",
        "name": "PROXY-c6ee492784b640e694f1da0201cd82c8po03_1",
        "role": "slave",
        "status": "normal"
      },
      {
        "az_code": "az1xahz",
        "frozen_flag": 0,
        "id": "191f3164f918463bb6aedeb6ba742920pn03",
        "name": "PROXY-c6ee492784b640e694f1da0201cd82c8po03_0",
        "role": "master",
        "status": "normal"
      }
    ],
    "pool_id": "c6ee492784b640e694f1da0201cd82c8po03",
    "pool_status": "normal",
    "port": 3306,
    "status": "open"
  },
  "readonly_instances": [
    {
      "available_zones": [
        {
          "code": "az1xahz",
          "description": "AZ 1"
        }
      ],
      "cpu_num": 4,
      "id": "83251d1398594b9fbfc8f1ab8b8228b2in03",
      "name": "replica-a392",
      "status": "normal",
      "weight": 100
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
