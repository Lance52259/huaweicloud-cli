# CreatePublisher

Create Publisher

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/publisher/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsPipeline CreatePublisher --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreatePublisher --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "en_name": "value",
    "logo_url": "value",
    "name": "value",
    "publisher_unique_id": "value",
    "source_url": "value",
    "support_url": "value",
    "user_id": "value",
    "website": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline CreatePublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
