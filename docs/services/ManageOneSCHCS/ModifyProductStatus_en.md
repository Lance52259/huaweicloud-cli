# ModifyProductStatus

Update the product status. The relevant actions include Bring online, Take offline, Publish, Partially publish, Cancel publishing, and Modify publishing scope.
1. When bringing a Cloud Federation with HCS online, you must associate all approval items with approval processes.
You can only associate internal approval processes with services of Cloud Federation with Huawei Cloud and Cloud Federation with HCS.
Request example:
product/v3.0/products/{product_id of a Cloud Federation with HCS service}/action

{ 
"action_type":"online",
"process_ids":[
{
      "action":"apply",
      "process_id": "Approval process ID"
     },
     {
      "action":"delete",
         "process_id": "Approval process ID"
     },
     {
         "action":"delay",
         "process_id": "Approval process ID"
     }
 ]
 }

Response example:
 {
     "result": true
}

2. When the Some VDCs option is selected when a service is published, the first-level VDC ID set within the visible scope must be transferred.
Request example:
{ 
  "action_type":"partial_publish",
  "ids": ["First-level VDC ID","First-level VDC ID"]
 }

Response example:
 {
     "result": true
}
3. Modify the publishing scope of a service in the unpublished, published, or online state.
Request example:
{ 
  "action_type":"modify_publish",
  "ids": ["First-level VDC ID","First-level VDC ID"]
}

4. Publish a service that is associated with approval processes and is visible to some VDCs.
Request example:
{
    "action_type": "partial_publish",
    "ids": ["First-level VDC ID"]
    "process_ids": [
        {
            "action": "apply",
            "process_id": "Approval process ID"
        },
        {
            "action": "clone",
            "process_id": "Approval process ID"
        }
    ]
}


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/product/v3.0/products/{{product_id}}/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --crs_local_version
    optional    string    header    The local version in the cloud federation HCS scenario.
  --product_id
    required    string    path    Indicates the product ID.
  --online_vdc_id
    optional    string    query    Online vdc id.
  --action_type
    required    string    body    Indicates the type of an action, including Bring online, Take offline, Publish, Partially publish, Cancel publishing, Modify publishing scope, Publish online, Offline cancel publishing, Partially publish online, Modify publishing online scope.
  --ids.[N]
    optional    array<string>    body    Indicates the VDC IDs specified when actionType is set to Partially publish, Modify publishing scope, or Bring online.
  --process_ids.[N].action
    optional    string    body    Action using the product.
  --process_ids.[N].process_id
    optional    string    body    Indicates the process ID.
  --request_source
    optional    string    body    The source of the request, which is used to identify the source of the request for the calling interface, the Manage One front-end page calls the front page, and the process ids will not be updated
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ModifyProductStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyProductStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_type": "value",
    "ids": [
      {}
    ],
    "process_ids": [
      {
        "action": "value",
        "process_id": "value"
      }
    ],
    "request_source": "value"
  },
  "path": {
    "product_id": "value"
  },
  "query": {
    "online_vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyProductStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```

## Common Error Codes

No built-in error code data for this service.
