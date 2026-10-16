# UpdateUserProjects

Associating or Disassociating a User from Projects         
call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/users/dac73ff9bac748f4baab5f67c978b591/projects"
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
- Request: `PUT /rest/vdc/v3.0/users/{{user_id}}/projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --attach_projects.[N]
    optional    array<string>    body    Indicates IDs of the resource spaces to be associated. Either attach_projects or dettach_projects must be selected.
  --dettach_projects.[N]
    optional    array<string>    body    Indicates IDs of the resource spaces to be disassociated. Either attach_projects or dettach_projects must be selected.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateUserProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateUserProjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attach_projects": [
      {}
    ],
    "dettach_projects": [
      {}
    ]
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateUserProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
