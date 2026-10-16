# GetScaleEvaluationsDevServer

This API is used to obtain supported scaling specifications of a Lite Server supernode and calculate the capacity. It is used when you need to know the scaling options supported by the Lite Server supernode so that you can select proper specifications when adjusting the supernode resources and evaluate the resource requirements after scaling. Before using this API, ensure that you have logged in to the system and have the permission to query the supernode scaling specifications, and the specified supernode exists. After the query, the API returns the list of supported scaling specifications and capacity calculation results, including the specification ID, CPU, memory, storage, and resource usage after scaling. If you do not have the required permission, the specified supernode does not exist, or no scaling specifications are available in the system, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/scale-evaluations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server supernode ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts GetScaleEvaluationsDevServer --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  evaluations.[N].is_sold_out
    boolean    Specifies whether a flavor is sold out.
  evaluations.[N].flavor
    string    Flavor information.
  evaluations.[N].resource_flavor
    string    Resource flavor.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "evaluations": [
    {
      "flavor": "physical.xx.8765",
      "is_sold_out": false,
      "resource_flavor": "modelarts.bm.abc.arm.ei.d"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
