# CreateLogStreamIndex

Creates an index for a specified flow.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/groups/{{group_id}}/stream/{{stream_id}}/index/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    'Project ID, account ID, log group ID, and log stream ID. For details about how to obtain them, see Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID.'
  --stream_id
    required    string    path    'Project ID, account ID, log group ID, and log stream ID. For details about how to obtain them, see Obtaining Project ID, Account ID, Log Group ID, and Log Stream ID.'
  --fullTextIndex.caseSensitive
    required    boolean    body    Case sensitive or not
  --fullTextIndex.enable
    required    boolean    body    Whether to enable full-text indexing
  --fullTextIndex.includeChinese
    required    boolean    body    Whether Chinese characters are contained
  --fullTextIndex.tokenizer
    required    string    body    User-defined word separator
  --logStreamId
    required    string    body    Log stream ID.
  --fastAnalysisSampleCount
    optional    integer    body    -
  --fields.[N].ascii.[N]
    optional    array<string>    body    special participator
  --fields.[N].caseSensitive
    optional    boolean    body    Case sensitive or not
  --fields.[N].fieldAnalysisAlias
    optional    string    body    -
  --fields.[N].fieldName
    optional    string    body    Field Name
  --fields.[N].fieldType
    optional    string    body    Field Type
  --fields.[N].includeChinese
    optional    boolean    body    Whether Chinese characters are contained
  --fields.[N].ltsSubFieldsInfoList.[N].fieldAnalysisAlias
    optional    string    body    -
  --fields.[N].ltsSubFieldsInfoList.[N].fieldName
    optional    string    body    Field Name
  --fields.[N].ltsSubFieldsInfoList.[N].fieldType
    optional    string    body    Field Type
  --fields.[N].ltsSubFieldsInfoList.[N].quickAnalysis
    optional    boolean    body    Quick Analysis
  --fields.[N].quickAnalysis
    optional    boolean    body    Quick Analysis
  --fields.[N].tokenizer
    optional    string    body    word participator
  --fullTextIndex.ascii.[N]
    optional    array<string>    body    special participator
  --sqlAnalysisEnable
    optional    boolean    body    Enable Visualization
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateLogStreamIndex --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateLogStreamIndex --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fastAnalysisSampleCount": 1,
    "fields": [
      {
        "ascii": [
          {}
        ],
        "caseSensitive": false,
        "fieldAnalysisAlias": "value",
        "fieldName": "collectTime",
        "fieldType": "long",
        "includeChinese": true,
        "ltsSubFieldsInfoList": [
          {
            "fieldAnalysisAlias": "value",
            "fieldName": "collectTime",
            "fieldType": "long",
            "quickAnalysis": true
          }
        ],
        "quickAnalysis": true,
        "tokenizer": ""
      }
    ],
    "fullTextIndex": {
      "ascii": [
        {}
      ],
      "caseSensitive": false,
      "enable": true,
      "includeChinese": true,
      "tokenizer": ", '\";=()[]{}@\u0026\u003c\u003e/:\\n\\t\\r"
    },
    "logStreamId": "value",
    "sqlAnalysisEnable": true
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "stream_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateLogStreamIndex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorCode": "SVCSTG.ALS.200200",
  "errorMessage": "add or update indexConfig successfully",
  "isQueryComplete": true,
  "result": "493d04ce-5130-4b07-88be-c5ae3b50bccb"
}
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "SVCSTG.ALS.200201",
  "errorMessage": "IndexConfigInfo check failed.",
  "isQueryComplete": true
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIGW.0301",
  "error_msg": "Incorrect IAM authentication information: decrypt token fail",
  "request_id": "b16cc9d789f34cd5196d8df065341788"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": null,
  "errorCode": "LTS.0203",
  "errorMessage": "Internal Server Error",
  "highLightFields": {},
  "isQueryComplete": true,
  "result": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
