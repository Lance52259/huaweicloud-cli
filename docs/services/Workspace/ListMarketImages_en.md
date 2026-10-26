# ListMarketImages

Obtains KooGallery images.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/market-images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_ids
    required    array<string>    query    Image ID. 1 to 100 image IDs are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListMarketImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListMarketImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_ids": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListMarketImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  images.[N].image_id
    string    Image ID.
  images.[N].min_disk
    integer    Minimum disk space (GB) required for running the image. The value ranges from 40 to 1,024.
  images.[N].created_at
    string    Creation time (UTC) in the format of yyyy-MM-ddTHH:mm:ssZ.
  images.[N].image_size
    string    Size of the image file, in byte.
  images.[N].updated_at
    string    Update time (UTC) in the format of yyyy-MM-ddTHH:mm:ssZ.
  images.[N].product_code
    string    Product ID of a KooGallery image.
  images.[N].max_ram
    string    Maximum memory (MB) of the image. The parameter value depends on the ECS specifications and is not configured.
  images.[N].market_resource_type_code
    string    KooGallery resource type code.
  images.[N].min_ram
    integer    Minimum memory size (MB) required for running the image. The parameter value depends on the ECS specifications and defaults to **0**.
  images.[N].os_type
    string    OS type: **Linux**, **Windows**, or **Other**.
  images.[N].image_type
    string    Image type. The value can be **gold** (public image), **private** (private image), or **shared** (shared image).
  images.[N].tags.[N]
    array<string>    Image tags.
  images.[N].platform
    string    Image platform type.
  images.[N].os_bit
    string    OS architecture, 32-bit or 64-bit.
  images.[N].os_version
    string    OS version.
  images.[N].name
    string    Image name.
  images.[N].market_service_type_code
    string    KooGallery service type code.
  images.[N].status
    string    Image status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "images": [
    {
      "created_at": "2023-09-21T01:12:11Z",
      "image_id": "string",
      "image_size": "string",
      "image_type": "string",
      "market_resource_type_code": "string",
      "market_service_type_code": "string",
      "max_ram": "string",
      "min_disk": 0,
      "min_ram": 0,
      "name": "string",
      "os_bit": "string",
      "os_type": "string",
      "os_version": "string",
      "platform": "string",
      "product_code": "string",
      "status": "string",
      "tags": [
        "string"
      ],
      "updated_at": "2023-09-21T12:00:44Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
