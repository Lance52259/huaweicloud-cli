# CreateMicroserviceRouteRule

This API is used to create a dark launch policy.

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/govern/route-rule/microservices/{{service_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    required    string    header    Enterprise project ID.
  --x-engine-id
    required    string    header    Instance ID of an exclusive microservice engine.
  --service_name
    required    string    path    Microservice name.
  --app_id
    optional    string    query    Application. If this parameter is left blank, **default** is used.
  --environment
    optional    string    query    Environment. If this parameter is left blank, **<empty>** is used.
  --[N].match.headers.<header>.caseInsensitive
    optional    boolean    body    Case insensitive or not.
  --[N].match.headers.<header>.exact
    optional    string    body    Exactly matched value.
  --[N].precedence
    optional    integer    body    Priority. A larger value indicates a higher priority.
  --[N].route.[N].name
    optional    string    body    Rule name.
  --[N].route.[N].tags.<tag>
    optional    string    body    Instance tag. Instances that meet the tag conditions are placed in this group.
  --[N].route.[N].weight
    optional    integer    body    Weight.
```

## Examples

1. Run `hcloud CSE CreateMicroserviceRouteRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE CreateMicroserviceRouteRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "match": {
      "headers": {
        "\u003cheader\u003e": {
          "caseInsensitive": true,
          "exact": "value"
        }
      }
    },
    "precedence": 1,
    "route": [
      {
        "name": "value",
        "tags": {
          "\u003ctag\u003e": "value"
        },
        "weight": 1
      }
    ]
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  },
  "query": {
    "app_id": "value",
    "environment": "value"
  }
}
```

```bash
hcloud CSE CreateMicroserviceRouteRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Result message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
