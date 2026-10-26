# ShowApprovalByProduct

Query approval processes based on product IDs.
1. When querying approval processes associated with a service, you can use the need_detail parameter to determine whether to query approval process details.
API request example:
rest/product/v3.0/{product_id}/approval?need_detail=true
API response example:
{
    "total": 2,
    "approvalList": [
        {
            "action": "apply",
            "action_Name": "{\"zh_CN\":\"Apply\",\"en_US\":\"Request\"}",
            "process_id": "Approval process ID"
            "process_details": "{\"create_time\":\"2022-07-29 09:18:36\",\"level\":1,\"user_name\":\"bss_admin\",\"description\":\"aa\",\"process_step_users\": [{\"vdc_name\":\"operationadministrator\",\"process_step_id\":\" Approval process ID\",\"step_users_name\":\"bss_admin\",\"step_id\":1,\"vdc_id\":\"0\"}] ,\"vdc_id\":\"0\",\"update_time\":\"2022-09-22 14:13:56\",\"user_id\":\"5836a76e6c15442da853726a2476763b\",\"name\":\"testLevel\",\"process_type\":\"system\",\"id\":\"d6037d92-0a24-4564-9a5b-63641e98accc\",\"status\":\"published\"}"
        },
        {
            "action": "clone",
            "action_Name": "{\"zh_CN\":\"Clone\",\"en_US\":\"Clone\"}",
            "process_id": "Approval process ID"
            "process_details": "{\"create_time\":\"2022-07-29 09:18:36\",\"level\":1,\"user_name\":\"bss_admin\",\"description\":\"aa\",\"process_step_users\":[{\"vdc_name\":\"operationadministrator\",\"process_step_id\":\"b0890b10-e1d4-49ca-a058-4299257393e6\",\"step_users_name\":\"bss_admin\",\"step_id\":1,\"vdc_id\":\"0\"}],\"vdc_id\":\"0\",\"update_time\":\"2022-09-22 14:13:56\",\"user_id\":\"5836a76e6c15442da853726a2476763b\",\"name\":\"testLevel\",\"process_type\":\"system\",\"id\":\"d6037d92-0a24-4564-9a5b-63641e98accc\",\"status\":\"published\"}"
        }
    ],
    "version": null
}
If need_detail is set to false, null is returned for the process_details parameter in the API response body.

2. Query approval processes associated with a specific approval item of a service. The action parameter can be used.
API request example:
rest/product/v3.0/{product_id}/approval?need_detail=true&action=apply
API response example:
{
    "total": 1,
    "approvalList": [
        {
            "action": "apply",
            "action_Name": "{\"zh_CN\":\"Apply\",\"en_US\":\"Request\"}",
            "process_id": "Approval process ID"
            "process_details": "{\"create_time\":\"2022-07-29 09:18:36\",\"level\":1,\"user_name\":\"bss_admin\",\"description\":\"aa\",\"process_step_users\":[{\"vdc_name\":\"operationadministrator\",\"process_step_id\":\"b0890b10-e1d4-49ca-a058-4299257393e6\",\"step_users_name\":\"bss_admin\",\"step_id\":1,\"vdc_id\":\"0\"}],\"vdc_id\":\"0\",\"update_time\":\"2022-09-22 14:13:56\",\"user_id\":\"5836a76e6c15442da853726a2476763b\",\"name\":\"testLevel\",\"process_type\":\"system\",\"id\":\"d6037d92-0a24-4564-9a5b-63641e98accc\",\"status\":\"published\"}"
        }
    ],
    "version": null
}

3. Query approval processes associated with a service when the service is published or brought online. The history parameter can be used.
API request example:
rest/product/v3.0/{product_id}/approval?need_detail=true&history=online
API response example:
{
    "total": 2,
    "approvalList": [
        {
            "action": "apply",
            "action_Name": "{\"zh_CN\":\"Apply\",\"en_US\":\"Request\"}",
            "process_id": "Approval process ID"
            "process_details": "{\"create_time\":\"2022-09-05 05:42:41\",\"level\":1,\"process_step_users\":[{\"process_step_id\":\"c856f0ab-5248-4d67-a690-a8a770db67af\",\"step_users_name\":\"bss_adm\",\"step_id\":1}],\"vdc_id\":\"-1\",\"third_system_id\":\"3\",\"update_time\":\"2022-09-05 05:42:41\",\"name\":\"test\",\"third_process_id\":\"05f3a2f1-053b-4b13-a68a-cf8090f7f4c5\",\"process_type\":\"external\",\"id\":\"05f3a2f1-053b-4b13-a68a-cf8090f7f4c5\",\"status\":\"published\"}"
        },
        {
            "action": "clone",
            "action_Name": "{\"zh_CN\":\"Clone\",\"en_US\":\"Clone\"}",
            "process_id": "Approval process ID"
            "process_details": "{\"create_time\":\"2022-11-14 08:12:13\",\"level\":1,\"process_step_users\":[{\"process_step_id\":\"5895569a-e54a-4f53-8459-ac4d7ecd2e6f\",\"step_users_name\":\"test\",\"step_id\":1}],\"vdc_id\":\"-1\",\"third_system_id\":\"3\",\"update_time\":\"2022-11-14 08:12:13\",\"name\":\"test\",\"third_process_id\":\"fc2b0142-d527-47eb-b9e9-da8c6f709be1\",\"process_type\":\"external\",\"id\":\"fc2b0142-d527-47eb-b9e9-da8c6f709be1\",\"status\":\"published\"}"
        }
    ],
    "version": null
}


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/{{product_id}}/approval`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --product_id
    required    string    path    Indicates the product ID.
  --need_detail
    required    boolean    query    Indicates whether approval details need to be queried.
  --action
    optional    string    query    Indicates the type of an action on a product.
  --history
    optional    string    query    Indicates the historical approval records for publishing or onlining status.
  --huawei_cloud_domain_id
    optional    string    query    Query the approval of HUAWEI CLOUD tenant associations.
  --huawei_cloud_vdc_id
    optional    string    query    Query the approval of HUAWEI CLOUD vdc associations.
  --limit
    optional    string    query    Indicates the number of pages range 1 to 999.
  --region_id
    optional    string    query    region id.
  --service_type
    optional    string    query    service type.
  --start
    optional    string    query    Indicates the page number range 0 to 9999.
  --vdc_id
    optional    string    query    VDC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowApprovalByProduct --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowApprovalByProduct --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "product_id": "value"
  },
  "query": {
    "action": "value",
    "history": "value",
    "huawei_cloud_domain_id": "value",
    "huawei_cloud_vdc_id": "value",
    "limit": "value",
    "need_detail": true,
    "region_id": "value",
    "service_type": "value",
    "start": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowApprovalByProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approvalList": [
    {
      "action": "apply",
      "actionName": "{\"zh_CN\":\"Applyfor\",\"en_US\":\"Applyfor\"}",
      "process_details": "jsonstring",
      "process_id": "string"
    }
  ],
  "total": "1"
}
```

## Common Error Codes

No built-in error code data for this service.
