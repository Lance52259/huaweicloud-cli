# CreateCocIssues

CreateExternalIssues Create a trouble ticket

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/external/issues/create`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --description
    required    string    body    description
  --impacted_cloud_services.[N]
    required    array<string>    body    Affected application ID. A maximum of 10 records are supported.
  --level
    required    string    body    Problem Level
    issues_level_1000 Fatal
    issues_level_2000 Critical
    issues_level_3000 General
  --reproduce_probability
    required    string    body    Recurrence Probability
    issues_reproduce_probability_1000 Occurs conditionally
    issues_reproduce_probability_2000 Conditional Probability
    issues_reproduce_probability_3000 Recurs Irregularly
    issues_reproduce_probability_4000 Hard to reproduce
  --root_cause_cloud_service.[N]
    required    array<string>    body    Responsibility application ID, which is mandatory. A maximum of one application ID is allowed.
  --ticket_type
    required    string    body    Type of issue
    issues_type_1000 Functionality Issues
    issues_type_2000 Performance Issues
    issues_type_3000 Reliability Issues
    issues_type_4000 Compatibility Issues
    Issues_type_5000 User Experience Issues
    issues_type_6000 Maintainability Issues
    Issues_type_7000 Change Issues
    issues_type_8000 Security Issues
    issues_type_9000 Engineering Implementation
    issues_type_10000 Delivery Deployment Issues
    issues_type_11000 LLD Planning Issues
    issues_type_12000 Vendor Issues
    issues_type_13000: consultation issues
    issues_type_14000 Requirement Issues
    issues_type_15000 Other Issues
  --title
    required    string    body    title
  --virtual_schedule_type
    required    string    body    Scheduling Type
    Reference: Enumeration
    issues_mgmt_virtual_schedule_type_1000 scheduling, schedule_scenes scheduling scenario, virtual_schedule_role scheduling role (mandatory), specified scheduling
    issues_mgmt_virtual_schedule_type_2000 individual. The issue_contact_person field is mandatory. Specify the owner.
  --creator
    optional    string    body    creator ID
  --enterprise_project
    optional    string    body    enterprise project ID
  --fount_time
    optional    integer    body    discovery time
  --issue_contact_person
    optional    string    body    ID of the issue owner.
  --regions.[N]
    optional    array<string>    body    area code. The maximum value is 100.
  --schedule_scenes
    optional    string    body    scheduling scenario ID.
  --source
    optional    string    body    Source of the problem
    issues_source_1000 Event
    issues_source_2000 Warroom
    issues_source_3000 alarm
  --source_id
    optional    string    body    problem source ID
  --virtual_schedule_role
    optional    string    body    scheduling role ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateCocIssues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateCocIssues --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "creator": "647703203b1e250e0085152a",
    "description": "xxx problem",
    "enterprise_project": "647703203b1e250e0085152a",
    "fount_time": 1716968654000,
    "impacted_cloud_services": [
      {}
    ],
    "issue_contact_person": "647703203b1e250e0085152a",
    "level": "issues_level_3000",
    "regions": [
      {}
    ],
    "reproduce_probability": "issues_reproduce_probability_1000",
    "root_cause_cloud_service": [
      {}
    ],
    "schedule_scenes": "647703203b1e250e0085152a",
    "source": "issues_source_1000",
    "source_id": "647703203b1e250e0085152a",
    "ticket_type": "issues_type_1000",
    "title": "xxx problem",
    "virtual_schedule_role": "647703203b1e250e0085152a",
    "virtual_schedule_type": "issues_mgmt_virtual_schedule_type_2000"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateCocIssues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.ticket_id
    string    Trouble Ticket No.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "ticket_id": "ISU20240528162217012349222"
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
