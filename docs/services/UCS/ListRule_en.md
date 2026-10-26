# ListRule

This API is used to query the permission policy list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/permissions/rules`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    The number of records allowed on each page when the list is queried by page. The default value is **-1**.
  --offset
    optional    integer    query    Start offset when the list is queried by page. The default value is **0**.
  --order
    optional    string    query    Sorting order when the list is queried by page. The value can be **desc** or **asc**.
  --order_by
    optional    string    query    Sorting parameter when the list is queried by page. The value can be **create_at** or **update_at**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ListRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ListRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS ListRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].kind
    string    API type.
  items.[N].apiVersion
    string    API version. The value is fixed at **v1** and cannot be changed.
  items.[N].metadata.uid
    string    Resource ID
  items.[N].metadata.name
    string    Resource name
  items.[N].metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  items.[N].metadata.namespace
    string    Namespace
  items.[N].metadata.labels.{*}
    string    Label
  items.[N].metadata.annotations.{*}
    string    Annotation
  items.[N].metadata.creationTimestamp
    string    Creation time
  items.[N].metadata.updateTimestamp
    string    Update time
  items.[N].metadata.resourceVersion
    string    Internal version of a resource
  items.[N].metadata.generation
    string    Generation of the desired resource state
  items.[N].metadata.managedFields.[N].manager
    string    Manager name
  items.[N].metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  items.[N].metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  items.[N].metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  items.[N].metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  items.[N].metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  items.[N].metadata.ownerReferences.[N].kind
    string    Type of the referent
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  items.[N].spec.iamUserIDs.[N]
    array<string>    IAM user information associated with the permission policy
  items.[N].spec.type
    string    Permission policy type. The value can be **readonly**, **develop**, **admin**, or **custom**.
  items.[N].spec.contents.[N].verbs.[N]
    array<string>    Action list
  items.[N].spec.contents.[N].resources.[N]
    array<string>    Resource list
  items.[N].spec.description
    string    Permission policy description
  total
    integer    Total number of records on all pages
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "metadata": {
        "creationTimestamp": "2023-10-08 09:15:36.526016 +0000 UTC",
        "name": "admin",
        "uid": "3dcdef78-65bb-11ee-bdf2-0255ac100033",
        "updateTimestamp": "2023-10-08 09:15:36.526016 +0000 UTC"
      },
      "spec": {
        "contents": [
          {
            "resources": [
              "*"
            ],
            "verbs": [
              "*"
            ]
          }
        ],
        "iamUserIDs": [
          "873395a21c8d4d8ba9e37d6d32debc41"
        ],
        "type": "admin"
      }
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
