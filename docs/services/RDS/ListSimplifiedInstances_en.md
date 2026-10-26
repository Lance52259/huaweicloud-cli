# ListSimplifiedInstances

Obtaining Details About a Specified Instance

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/simplified-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_ids.[N]
    required    array<string>    body    Instance ID set
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSimplifiedInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSimplifiedInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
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
hcloud RDS ListSimplifiedInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "availability_zone_ids": [
        "cn-southwest-244a",
        "cn-southwest-244a"
      ],
      "current_actions": [
        "SHUTDOWN_SERVER"
      ],
      "engine_name": "postgresql",
      "engine_version": "14.6.0",
      "enterprise_project_id": "0",
      "frozen": false,
      "id": "5f2eb282c0e14346acfde50f91e6cc96in03",
      "instance_status": "shutdown",
      "name": "rds-41b5",
      "pay_model": "0",
      "read_only_instances": [],
      "spec_code": "rds.pg.n1.large.2.ha",
      "type": "Ha",
      "volume_size": 80,
      "volume_type": "CLOUDSSD"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
