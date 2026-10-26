# ShowResourceStatus

Querying the Alarm Status of a Resource Set, and a maximum of 100 records can be queried each time.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/mosmservice/v1/resources/alarmstatus`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resIds
    required    string    query    ResId list corresponding to the resource to be queried. ((The array length cannot exceed 100.))
  --resType
    required    string    query    Type of resource to be queried.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowResourceStatus --cli-profile=profileName --resIds=value --resType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "resId": "demoResId0",
    "status": {
      "alarmDetails": {
        "critical": 0,
        "major": 0,
        "minor": 2,
        "warning": 1
      },
      "serviceStatus": "NORMAL"
    }
  },
  {
    "resId": "demoResId1",
    "status": {
      " alarmDetails": {
        "critical": 0,
        "major": 2,
        "minor": 0,
        "warning": 1
      },
      "serviceStatus": "TREACHEROUS"
    }
  },
  {
    "resId": "demoResId2",
    "status": {
      " alarmDetails": {
        "critical": 1,
        "major": 0,
        "minor": 0,
        "warning": 1
      },
      "serviceStatus": "HIGHRISK"
    }
  }
]
```

## Common Error Codes

No built-in error code data for this service.
