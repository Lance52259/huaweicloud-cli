# ListReplicationProfiles

This API is used to query publication and subscription profiles of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/replication/profiles`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance Id.
  --agent_type
    optional    string    query    Agent type.
    
    snapshot: snapshot agent.
    log_reader: log reader agent.
    distribution: distribution agent.
    merge: merge agent.
    queue_reader: queue reader agent.
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter.
```

## Examples

1. Run `hcloud RDS ListReplicationProfiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListReplicationProfiles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "agent_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListReplicationProfiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "profiles": [
    {
      "agent_type": "log_reader",
      "description": "Agent profile for detailed history logging.",
      "is_def_profile": true,
      "profile_id": "3",
      "profile_name": "Verify that automation is enabled."
    }
  ],
  "total_count": 1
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
