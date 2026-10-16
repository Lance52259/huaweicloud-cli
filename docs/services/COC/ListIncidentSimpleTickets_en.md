# ListIncidentSimpleTickets

This API supports paginated queries for incident ticket lists using limit and offset parameters.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/incident-tickets`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    limit specifies the number of records per page. This value must be an integer greater than or equal to 1, indicating the maximum number of entries returned per page during paginated queries.
  --offset
    optional    integer    query    offset indicates the current page number to query, where 1 represents the first page.
```

## Examples

```bash
hcloud COC ListIncidentSimpleTickets --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
  data.total
    integer    Total number of incident tickets queried
  data.IncidentSimpleTicketInfos.[N].title
    string    Incident title
  data.IncidentSimpleTicketInfos.[N].ticket_id
    string    Incident ticket number
  data.IncidentSimpleTicketInfos.[N].description
    string    Incident description
  data.IncidentSimpleTicketInfos.[N].status
    string    Incident Status
    Reference：Enum [Incident Status](coc_api_04_03_001_006.xml) incident_status
  data.IncidentSimpleTicketInfos.[N].level
    string    Incident Level
    Reference：Enum [Incident Level](coc_api_04_03_001_006.xml) incident_level
  data.IncidentSimpleTicketInfos.[N].enterprise_project
    string    Enterprise Project ID
  data.IncidentSimpleTicketInfos.[N].source
    string    ticket source
    Reference：Enum [Incident Source](coc_api_04_03_001_006.xml) incident_source
  data.IncidentSimpleTicketInfos.[N].creator
    string    Creator's employee ID
  data.IncidentSimpleTicketInfos.[N].assignee.[N]
    array<string>    Current assignee(s) (displayed as a list of assignee user IDs if multiple)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "IncidentSimpleTicketInfos": [
      {
        "assignee": [
          "001427162ad8453ba6678d7cdb36bb59"
        ],
        "creator": "653989085ba7487184d7cf219b8aa51e",
        "description": "incident description",
        "enterprise_project": "0",
        "level": "level_50",
        "source": "incident_source_manual",
        "status": "INCIDENT_STATUS_TRIGGERED",
        "ticket_id": "IM202506091611180193863384",
        "title": "incident title"
      }
    ],
    "total": 1
  },
  "error_code": "GOM.00000000",
  "error_msg": null,
  "provider_code": 49
}
```
### Error response example (HTTP 400)

```json
{
  "data": null,
  "error_code": "GOM.00007256",
  "error_msg": "Param Error",
  "provider_code": 49
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
