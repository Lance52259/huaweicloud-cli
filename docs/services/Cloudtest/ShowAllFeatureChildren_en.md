# ShowAllFeatureChildren

Obtaining the directory and feature Tree

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v5/features/{{feature_id}}/children`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --feature_id
    required    string    path    -
  --activity
    optional    string    body    Activity
  --contain_total
    optional    boolean    body    Indicates whether to include test cases.
  --owner
    optional    string    body    Owner
  --page_number
    optional    integer    body    Page Number
  --page_size
    optional    integer    body    Page Size
  --project_uuid
    optional    string    body    Project ID
  --service_type
    optional    string    body    Case Service Type
  --sort_type
    optional    string    body    Sorting Type
  --stage
    optional    string    body    Stage
  --task_uri
    optional    string    body    Task Uri
  --version_uri
    optional    string    body    Version URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowAllFeatureChildren --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowAllFeatureChildren --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "activity": "1",
    "contain_total": true,
    "owner": "15a9eb8ee74a",
    "page_number": 1,
    "page_size": 10,
    "project_uuid": "true",
    "service_type": "1",
    "sort_type": "desc",
    "stage": "1",
    "task_uri": "15a9eb8ee74a",
    "version_uri": "15a9eb8ee74a"
  },
  "path": {
    "feature_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ShowAllFeatureChildren --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].uri
    string    Resource URI
  result.value.[N].type
    string    Resource Type
  result.value.[N].author
    string    Author
  result.value.[N].name
    string    Name
  result.value.[N].rank
    integer    Rank
  result.value.[N].owner
    string    Owner
  result.value.[N].frequence
    string    Frequency value
  result.value.[N].region
    string    Region
  result.value.[N].last_modifier
    string    Last Modifier
  result.value.[N].last_modified
    string    Last Modify time
  result.value.[N].last_modified_timestamp
    integer    Last Modify timestamp
  result.value.[N].last_change_time
    string    Last change time
  result.value.[N].version_uri
    string    Version URI
  result.value.[N].origin_uri
    string    Source Resource URI
  result.value.[N].parent_uri
    string    Parent Resource URI
  result.value.[N].parent_path
    string    Parent Resource Path
  result.value.[N].creation_version_uri
    string    Creation Version URI
  result.value.[N].creation_date
    string    Creation Time
  result.value.[N].creation_date_timestamp
    integer    Creation Timestamp
  result.value.[N].author_name
    string    Creator Name
  result.value.[N].comment
    string    remark
  result.value.[N].number
    string    number
  result.value.[N].is_feature
    string    Feature or Not
  result.value.[N].relate_htsm
    string    Associated Feature
  result.value.[N].aw_unique_id
    string    aw id
  result.value.[N].test_mind_id
    string    Brain map ID
  result.value.[N].test_mind_url
    string    Brain map URL
  result.value.[N].project_uuid
    string    Project ID
  result.value.[N].case_total
    integer    Total number of test cases
  result.value.[N].execd_total
    integer    Total number of executions
  result.value.[N].is_direct_relation
    boolean    is direct relation
  result.value.[N].has_child
    boolean    Whether there are sub-features
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "aw_unique_id": "0",
        "case_total": 1,
        "comment": "remark",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_uri": "001s16gt68e",
        "execd_total": 1,
        "frequence": "fb567305-6c30-4fdc-aa51-b3cc83a96ceb",
        "has_child": true,
        "is_direct_relation": true,
        "is_feature": "1",
        "last_change_time": "string",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "name": "Bob",
        "number": "number",
        "origin_uri": "001rv5i9u14",
        "owner": "owner",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "project_uuid": "7568jtfrc324e15a9eb8ee74a96a474",
        "rank": 1,
        "region": "cn-north-7",
        "relate_htsm": "0",
        "test_mind_id": "saw2aw7x4sjk",
        "test_mind_url": "7ws37623xf20",
        "type": "TestVersion",
        "uri": "001s16gt6q5",
        "version_uri": "001s16gt68e"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
