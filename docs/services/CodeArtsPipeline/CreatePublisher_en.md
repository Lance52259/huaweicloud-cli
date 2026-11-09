# CreatePublisher

Create Publisher

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/publisher/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --en_name
    required    string    body    **Definition:**
    Publisher name (English).
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    required    string    body    **Definition:**
    Publisher name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --support_url
    required    string    body    **Definition:**
    Publisher help address.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --description
    optional    string    body    **Definition:**
    Publisher description.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --logo_url
    optional    string    body    **Definition:**
    Publisher icon URL.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --publisher_unique_id
    optional    string    body    **Definition**:
    Publisher ID. Obtain the ID by calling the API for [querying publisher details](ShowPublisher.xml).
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --source_url
    optional    string    body    **Definition:**
    Source code address of the publisher.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --user_id
    optional    string    body    **Definition:**
    User ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --website
    optional    string    body    **Definition:**
    Publisher website URL.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline CreatePublisher --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreatePublisher --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "en_name": "string",
    "logo_url": "string",
    "name": "string",
    "publisher_unique_id": "string",
    "source_url": "string",
    "support_url": "string",
    "user_id": "string",
    "website": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline CreatePublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
