# DeleteTranscodeProduct

Deletes a transcoded output.

- Service: VOD (VOD)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/asset/transcode-product`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    optional    string    body    Media asset ID.
  --delete_infos.[N].group_id
    optional    string    body    Template group ID.
  --delete_infos.[N].products.[N].url
    optional    string    body    Deleted product URL.
  --delete_type
    optional    string    body    **GROUP**: Deletion at the template group level
    **PRODUCT**: Deletion at the product level
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD DeleteTranscodeProduct --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD DeleteTranscodeProduct --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id": "string",
    "delete_infos": [
      {
        "group_id": "string",
        "products": [
          {
            "url": "string"
          }
        ]
      }
    ],
    "delete_type": "GROUP"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD DeleteTranscodeProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asset_id
    string    Media asset ID assigned by VOD. This parameter can only be queried but cannot be modified.
  status
    string    **SUCCESS**: successful
    **FAIL**: failed
    **PARTIAL_SUCCESS**: partially successful
  deleted_products.[N].group_id
    string    Template group ID.
  deleted_products.[N].products.[N].url
    string    Deleted product URL.
  failed_products.[N].group_id
    string    Template group ID.
  failed_products.[N].fail_reason
    string    Cause of the failure to delete a template group.
  failed_products.[N].products.[N].url
    string    Deleted product URL.
  failed_products.[N].products.[N].fail_reason
    string    Cause of the failure to delete a product.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset_id": "string",
  "deleted_products": [
    {
      "group_id": "string",
      "products": [
        {
          "url": "string"
        }
      ]
    }
  ],
  "failed_products": [
    {
      "fail_reason": "string",
      "group_id": "string",
      "products": [
        {
          "fail_reason": "string",
          "url": "string"
        }
      ]
    }
  ],
  "status": "SUCCESS"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
