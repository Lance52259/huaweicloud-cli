# CreateLoadIkThesaurus

This API is used to load a custom word dictionary stored in OBS.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/thesaurus`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateLoadIkThesaurus/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "test-bucket",
    "extra_main_object": "word/extraMain.txt",
    "extra_stop_object": "word/extraStop.txt",
    "main_object": "word/main.dic",
    "static_main_object": "word/staticMain.txt",
    "static_stop_object": "word/staticStop.txt",
    "stop_object": "word/stop.dic",
    "synonym_object": "word/synonym.dic"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS CreateLoadIkThesaurus/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
