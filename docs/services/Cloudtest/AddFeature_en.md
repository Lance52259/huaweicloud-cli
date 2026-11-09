# AddFeature

Adding directory information

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/features`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    name
  --comment
    optional    string    body    Remarks
  --ignore_duplicate_name
    optional    boolean    body    Whether to ignore duplicate names
  --is_feature
    optional    string    body    Whether it is a feature. The options are as follows, 1-feature 2-directory
  --number
    optional    string    body    No.
  --owner
    optional    string    body    Owner
  --parent_uri
    optional    string    body    Parent node URI
  --project_uuid
    optional    string    body    Project UUID
  --version_uri
    optional    string    body    Version URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest AddFeature --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest AddFeature --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "comment": "Remarks field",
    "ignore_duplicate_name": false,
    "is_feature": "1",
    "name": "Feature 01",
    "number": "Feature 01",
    "owner": "User 01",
    "parent_uri": "15a9eb8ee74a",
    "project_uuid": "75as2dc32434fyhu9eb8ee74a2s2a474",
    "version_uri": "15a9eb8ee74a"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest AddFeature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error; ok|failed
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.uri
    string    Resource URI
  result.value.type
    string    Resource Type
  result.value.author
    string    Author
  result.value.name
    string    Name
  result.value.rank
    integer    Rank
  result.value.owner
    string    Owner
  result.value.frequence
    string    Frequency value
  result.value.region
    string    Region
  result.value.last_modifier
    string    Last Modifier
  result.value.last_modified
    string    Last Modify time
  result.value.last_modified_timestamp
    integer    Last Modify timestamp
  result.value.last_change_time
    string    Last change time
  result.value.version_uri
    string    Version URI
  result.value.origin_uri
    string    Source Resource URI
  result.value.parent_uri
    string    Parent Resource URI
  result.value.parent_path
    string    Parent Resource Path
  result.value.creation_version_uri
    string    Creation Version URI
  result.value.creation_date
    string    Creation Time
  result.value.creation_date_timestamp
    integer    Creation Timestamp
  result.value.author_name
    string    Creator Name
  result.value.comment
    string    remark
  result.value.number
    string    number
  result.value.is_feature
    string    Feature or Not
  result.value.relate_htsm
    string    Associated Feature
  result.value.aw_unique_id
    string    aw id
  result.value.test_mind_id
    string    Brain map ID
  result.value.test_mind_url
    string    Brain map URL
  result.value.project_uuid
    string    Project ID
  result.value.case_total
    integer    Total number of test cases
  result.value.execd_total
    integer    Total number of executions
  result.value.is_direct_relation
    boolean    is direct relation
  result.value.has_child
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
    string    Service address for handling the request, which is returned only internally.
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
    "value": {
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
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
