# ListOffers

Queries the offering list of a specified connector

- Service: EDS (EDS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/offers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
  --offer_name
    optional    string    body    Invitation name
  --page
    optional    integer    body    Pagination
  --size
    optional    integer    body    Page size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EDS ListOffers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EDS ListOffers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "offer_name": "value",
    "page": 1,
    "size": 1
  },
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EDS ListOffers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total
  entities.[N].offer_id
    string    Contract id
  entities.[N].offer_code
    string    Contract code
  entities.[N].offer_name
    string    Contract name
  entities.[N].offer_description
    string    Contract description
  entities.[N].create_time
    string    Contract creation time.
  entities.[N].offer_status
    string    Contract status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "create_time": "string",
      "offer_code": "string",
      "offer_description": "string",
      "offer_id": "string",
      "offer_name": "string",
      "offer_status": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
