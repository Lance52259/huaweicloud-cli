# PublishAppMessage

Sending an Application Message

- Service: SMN (SMN)
- API Version: v2
- Request: `POST /v2/{{project_id}}/notifications/endpoints/{{endpoint_urn}}/publish`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_urn
    required    string    path    Specifies the unique resource identifier of the endpoint. To obtain it, see [Querying the Endpoints of an Application](smn_api_58004.xml).
  --message
    optional    string    body    Select either message or message_structure.
    
    message: Publish an application message.
    
    message_structure: Publish an application message using a message structure.
    
    Specifies the message content. HMS, APNS, and APNS_SANDBOX are supported.
    
    HMS is a platform for developers to push Android messages.
    
    APNS and APNS_SANDBOX are platforms for pushing iOS messages.
    
    Message content for HMS cannot exceed 2 KB.
    
    Message content for APNS and APNS_SANDBOX cannot exceed 4 KB.
    
    For details about the message content format requirements of the push platform, see the format of the application message body.
    
    HMS transparent push message
    
    {
      "hps": {
        "msg": {
          "type": 1,
          "body": {
            "key": "value"
          }
        }
      }
    }
    
    Huawei notification push message
    
    {
      "hps": {
        "msg": {
          "type": 3,
          "body": {
            "content": "Push message content",
            "title": "Push message content"
          },
          "action": {
            "type": 1,
            "param": {
              "intent": "#Intent;compo=com.rvr/.Activity;S.W=U;end"
            }
          }
        },
        "ext": {
          "biTag": "Trump",
          "icon": "http://upload.w.org/00/150pxsvg.png"
        }
      }
    }
    
    Apple platform message
    {
      "aps": {
        "alert": "hello world"
      }
    }
  --message_structure
    optional    string    body    Specifies the message content. HMS, APNS, and APNS_SANDBOX are supported.
    
    HMS is a platform for developers to push Android messages.
    
    APNS and APNS_SANDBOX are platforms for pushing iOS messages.
    
    Message content for HMS cannot exceed 2 KB.
    
    Message content for APNS and APNS_SANDBOX cannot exceed 4 KB.
    
    For details about the message content format requirements of the push platform, see the format of the application message body.
    
    HMS transparent push message
    
    {
      "HMS": {
        "hps": {
          "msg": {
            "type": 1,
            "body": {
              "key": "value"
            }
          }
        }
      }
    }
    
    Huawei notification push message
    
    {
      "HMS": {
        "hps": {
          "msg": {
            "type": 3,
            "body": {
              "content": "Push message content",
              "title": "Push message content"
            },
            "action": {
              "type": 1,
              "param": {
                "intent": "#Intent;compo=com.rvr/.Activity;S.W=U;end"
              }
            }
          },
          "ext": {
            "biTag": "Trump",
            "icon": "http://upload.w.org/00/150pxsvg.png"
          }
        }
      }
    }
    
    Apple platform message
    
    {
      "APNS": {
        "aps": {
          "alert": "hello world"
        }
      }
    }
  --time_to_live
    optional    string    body    Specifies message TTL (counting from the time when you make the sending request).SMN will count the time a message already consumed in the SMN system before forwarding it to the mobile push platform. The message will be forwarded only when the time it consumed in SMN is less than the TTL, and the consumed time is deducted from the TTL. If the consumed time has exceeded the TTL, the message will be discarded.The time period is measured in seconds, and the default TTL is 3600s (one hour). The retention period must be a positive integer less than or equal to 86,400 (3600 x 24).
```

## Examples

1. Run `hcloud SMN PublishAppMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN PublishAppMessage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "message": "value",
    "message_structure": "value",
    "time_to_live": "value"
  },
  "path": {
    "endpoint_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud SMN PublishAppMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message_id
    string    Specifies the message ID, which is unique.
  request_id
    string    Specifies the request ID, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message_id": "bf94b63a5dfb475994d3ac34664e24f2",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
