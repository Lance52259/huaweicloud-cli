# ListAllEnums

Query the enumerated list.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v1/enums`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ManageOneOCHCS ListAllEnums --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enums": [
    {
      "createTime": 1558405864546,
      "description": "true or false",
      "descriptionEnUs": null,
      "details": [
        {
          "description": null,
          "descriptionEnUs": null,
          "enumId": "07BEAF1A44EA4AB6857791F2CAACD368",
          "hide": false,
          "id": "1973D4A5674B49B78C118BC5A624A507",
          "name": "yes",
          "nameEnUs": "True",
          "paramSeq": 0,
          "value": "true"
        },
        {
          "description": null,
          "descriptionEnUs": null,
          "enumId": "07BEAF1A44EA4AB6857791F2CAACD368",
          "hide": false,
          "id": "85242AD901D74A0BB922FCFF7129A2C0",
          "name": "no",
          "nameEnUs": "False",
          "paramSeq": 0,
          "value": "false"
        }
      ],
      "enumType": null,
      "id": "07BEAF1A44EA4AB6857791F2CAACD368",
      "name": "whether",
      "nameEnUs": null,
      "updateTime": 1558405864546,
      "updateUser": null
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
