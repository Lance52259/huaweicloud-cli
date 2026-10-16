# BindUserRole

Associating role based on user id and project_id

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT "https://ip:port/rest/vdc/v3.1/users/02a360946d0c432ead6af207d4221813/projects/384e014c1a7348ea8f3c8391472c67ff/roles/00000000-0000-0000-0000-000000000002"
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
- Request: `PUT /rest/vdc/v3.1/users/{{user_id}}/projects/{{project_id}}/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --role_id
    required    string    path    Role ID.
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS BindUserRole --cli-profile=profileName --project_id=value --role_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
