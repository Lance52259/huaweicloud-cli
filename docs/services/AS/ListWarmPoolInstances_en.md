# ListWarmPoolInstances

Querying Instance Information in a Warm Pool

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Scaling Group ID
  --limit
    optional    integer    query    The number of records queried, default is 20 if not specified, with a maximum of 100.
  --marker
    optional    string    query    Query the pagination marker for warm pool instances.
```

## Examples

```bash
hcloud AS ListWarmPoolInstances --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    Specifies the marker of next page.
  warm_pool_instances.[N].id
    string    Warm Pool Instance ID
  warm_pool_instances.[N].instance_id
    string    Corresponding virtual machine ID
  warm_pool_instances.[N].name
    string    Name of the Warm Pool Instance
  warm_pool_instances.[N].status
    string    Status of Warm Pool Instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "next_marker": "xxxx"
  },
  "warm_pool_instances": [
    {
      "id": "xxxx",
      "instance_id": "xxxxx",
      "name": "xxxx",
      "status": "PENDING"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
