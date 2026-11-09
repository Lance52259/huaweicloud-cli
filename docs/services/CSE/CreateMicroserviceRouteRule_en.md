# CreateMicroserviceRouteRule

This API is used to create a dark launch policy.

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/govern/route-rule/microservices/{{service_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE CreateMicroserviceRouteRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE CreateMicroserviceRouteRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "match": {
      "headers": {
        "\u003cheader\u003e": {
          "caseInsensitive": false,
          "exact": "test"
        }
      }
    },
    "precedence": 1,
    "route": [
      {
        "name": "rule_1",
        "tags": {
          "\u003ctag\u003e": "1.0.0"
        },
        "weight": 20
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE CreateMicroserviceRouteRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
