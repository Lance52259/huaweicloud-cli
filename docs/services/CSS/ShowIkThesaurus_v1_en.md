# ShowIkThesaurus

This API is used to query the loading status of a custom word dictionary.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/thesaurus`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose word dictionary status you want to query
```

## Examples

```bash
hcloud CSS ShowIkThesaurus/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Loading status.
    
    - **Loaded** indicates that the loading succeeded.
    - **Loading** indicates that the loading is in progress.
    - **Failed** indicates that the loading failed.
  bucket
    string    OBS bucket for storing word dictionary files.
  mainObj
    string    Main word dictionary file.
  stopObj
    string    Stop word dictionary file.
  synonymObj
    string    Synonym dictionary file.
  staticMainObj
    string    Static subject lexicon file object.
  staticStopObj
    string    Static subject lexicon file object.
  extraMainObj
    string    Extra main word library file object.
  extraStopObj
    string    Extra stopword library object.
  updateTime
    string    Latest update time of a dictionary.
  updateDetails
    string    Update details.
  clusterId
    string    ID of the cluster where a custom word dictionary you want to configure.
  id
    string    ID of the word dictionary.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket": "test-bucket",
  "clusterId": "ea244205-d641-45d9-9dcb-ab2236bcd07e",
  "id": "e766bd5a-79b0-4d1a-8402-fdeb017a36d1",
  "mainObj": "word/main.txt",
  "operateStatus": "success",
  "status": "Loaded",
  "stopObj": "word/stop.txt",
  "synonymObj": "word/synonym.txt",
  "updateDetails": "allinstancesareloadedsuccessfully.",
  "updateTime": 1521184757000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
