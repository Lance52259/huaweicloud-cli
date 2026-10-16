# ListFunctionReservedInstances

This API is used to query the number of instances reserved for a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/reservedinstances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Maximum number of functions to obtain in a request.
    
    Maximum value: 400
    The default value is 400, which is used when this parameter is not specified or is 0 or greater than 400.
    If it is less than 0, an error is reported.
  --marker
    optional    string    query    Final record queried last time.
  --urn
    optional    string    query    URN of a function whose number of reserved instances is to be queried.
```

## Examples

```bash
hcloud FunctionGraph ListFunctionReservedInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  reservedinstances.[N].func_urn
    string    Function URN.
  reservedinstances.[N].count
    integer    Number of reserved instances.
  page_info.next_marker
    integer    Next read location.
  page_info.previous_marker
    integer    Previous read location.
  page_info.current_count
    integer    Number of items on the current page.
  count
    integer    Number of functions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": 2,
    "previous_marker": 0
  },
  "reservedinstances": [
    {
      "count": 2,
      "func_urn": "urn:fss:xxxxx:46b6f338fc3445b8846c71dfb1fbxxxx:function:csharp:test2-0:latest"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
