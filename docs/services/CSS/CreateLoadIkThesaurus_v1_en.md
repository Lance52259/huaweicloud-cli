# CreateLoadIkThesaurus

This API is used to load a custom word dictionary stored in OBS.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/thesaurus`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster where a custom word dictionary you want to configure.
  --bucket_name
    required    string    body    OBS bucket where the word dictionary file is stored. (The bucket type must be **Standard** or **Infrequent Access**. **Archive** is not supported).
  --extra_main_object
    optional    string    body    Synonym word dictionary file, which must be a text file encoded in UTF-8 without BOM. Each line contains a group of words. The maximum file size is 100 MB.
  --extra_stop_object
    optional    string    body    Synonym word dictionary file, which must be a text file encoded in UTF-8 without BOM. Each line contains a group of words. The maximum file size is 100 MB.
  --main_object
    optional    string    body    Main word dictionary file object, which must be a text file encoded in UTF-8 without BOM. Each line contains a word. The maximum file size is 100 MB.
    At least one of the **main_object**, **stop_object**, and **synonym_object** parameters must be configured.
    
    Only one main word dictionary can be loaded at a time.
  --static_main_object
    optional    string    body    Synonym word dictionary file, which must be a text file encoded in UTF-8 without BOM. Each line contains a group of words. The maximum file size is 100 MB.
  --static_stop_object
    optional    string    body    Synonym word dictionary file, which must be a text file encoded in UTF-8 without BOM. Each line contains a group of words. The maximum file size is 100 MB.
  --stop_object
    optional    string    body    Stop word dictionary file object, which must be a text file encoded in UTF-8 without BOM. Each line contains a word. The maximum file size is 20 MB.
    
    At least one of the **main_object**, **stop_object**, and **synonym_object** parameters must be configured.
  --synonym_object
    optional    string    body    Synonym word dictionary file, which must be a text file encoded in UTF-8 without BOM. Each line contains a group of words. The maximum file size is 20 MB.
    
    At least one of the **main_object**, **stop_object**, and **synonym_object** parameters must be configured.
```

## Examples

1. Run `hcloud CSS CreateLoadIkThesaurus/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_name": "value",
    "extra_main_object": "value",
    "extra_stop_object": "value",
    "main_object": "value",
    "static_main_object": "value",
    "static_stop_object": "value",
    "stop_object": "value",
    "synonym_object": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
