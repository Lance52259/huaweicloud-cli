# ListApplications

Query application List.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --app_id
    optional    string    query    Indicates the app id(length is 32).
  --domain_id
    optional    string    query    Indicates the domian id.
  --enterprise_id
    optional    string    query    Indicates the quota unit id(length is 32).
  --incharger
    optional    string    query    Indicates the incharger(length is from 0 to 64).
  --name
    optional    string    query    Indicates the application department(length is from 1 to 64).
  --pageNo
    optional    string    query    Indicates the start position for pagination query. The default value is 1.
  --pageSize
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100. The default value is 10.
  --project_id
    optional    string    query    Indicates the resource space id(DEPRECATED).
  --sortKey
    optional    string    query    Indicates the sort key(name supported).
  --sortOrder
    optional    string    query    Indicates the sort order(asc or desc).
  --status
    optional    string    query    Indicates the application status(running, waiting_commit, waiting_approval, waiting_delete).
  --top_vdc_id
    optional    string    query    Indicates the upper vdc id(length is 32).
  --type_id
    optional    string    query    Indicates the application type id(length is 32).
  --vdc_id
    optional    string    query    Indicates the vdc id(length is 32).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApplications --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "app_id": "value",
    "domain_id": "value",
    "enterprise_id": "value",
    "incharger": "value",
    "name": "value",
    "pageNo": "value",
    "pageSize": "value",
    "project_id": "value",
    "sortKey": "value",
    "sortOrder": "value",
    "status": "value",
    "top_vdc_id": "value",
    "type_id": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application": [
    {
      "alarm": {
        "critical": 0,
        "major": 0,
        "minor": 0,
        "warning": 0
      },
      "attachmentId": "attachmentId1",
      "attachmentName": "attachment",
      "attachmentSize": "1024",
      "comment": "approved",
      "create_time": "2019-03-21 12:57:19",
      "creator": "B",
      "descriptions": "9e5466bsdfsdf89sdfsdf3sdfsdf7cea3e637503",
      "id": "123k1j2-b3jkjkj-21n3jl12-3lioixo1-huxouhug32",
      "inCharger": "A",
      "inchargerDescription": "xxx",
      "inchargerEmail": "xxxx@example.com",
      "inchargerPhone": "xxxx",
      "name": "application_1",
      "portal": [
        {
          "description": "Management console 2",
          "name": "Cloud Environment"
        },
        {
          "description": "Management console （ABC）1",
          "name": "Local Environment"
        }
      ],
      "project": {
        "id": "12sdew334",
        "name": "project_1"
      },
      "status": "online",
      "supporter": "C",
      "supporterDescription": "xxx",
      "supporterEmail": "xxxx@example.com",
      "supporterPhone": "xxxx",
      "type": {
        "id": "su23233239",
        "name": "bigDataApplication"
      },
      "vdc": {
        "id": "123fe34",
        "name": "vdc_1"
      },
      "version": "v3"
    },
    {
      "alarm": {
        "critical": 0,
        "major": 0,
        "minor": 0,
        "warning": 0
      },
      "attachmentId": "attachmentId2",
      "attachmentName": "attachment",
      "attachmentSize": "1024",
      "comment": "approved",
      "create_time": "2019-03-22 15:52:11",
      "creator": "F",
      "descriptions": "9e54sdfsdfdfdsfdsfbsdfsdfcea3e637503",
      "id": "1w12aweaw2-b312312-21ndf12-3eaweawxo1-huxgfr332",
      "inCharger": "D",
      "inCharger_infos": [
        {
          "description": "xxx",
          "email": "xxx@example.com",
          "name": "xxx",
          "phone": "xx-xxxx"
        },
        {
          "description": "xxx",
          "email": "xx@example.com",
          "name": "xxx1",
          "phone": "xx-xxx"
        }
      ],
      "inchargerDescription": "xxx",
      "inchargerEmail": "xxxx@example.com",
      "inchargerPhone": "xxx",
      "name": "application_2",
      "portal": [
        {
          "description": "Management console 2",
          "name": "Cloud Environment"
        },
        {
          "description": "Management console （ABC）1",
          "name": "Local Environment"
        }
      ],
      "project": {
        "id": "aweaweaw334",
        "name": "project_2"
      },
      "status": "offline",
      "supporter": "G",
      "supporterDescription": "xxx",
      "supporterEmail": "xxxx@example.com",
      "supporterPhone": "xxx",
      "supporter_infos": [
        {
          "description": "xxx",
          "email": "xxx@example.com",
          "name": "xxx",
          "phone": "xx-xxx"
        },
        {
          "description": "xxx",
          "email": "xxxx@example.com",
          "name": "xxxx2",
          "phone": "xxx-xxxx"
        }
      ],
      "type": {
        "id": "su23233239r",
        "name": "bigDataApplication"
      },
      "vdc": {
        "id": "12as33ar34",
        "name": "vdc_2"
      },
      "version": "v3"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
