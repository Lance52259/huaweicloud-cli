# ShowResourceStatus

查询资源集的告警状态,单次最多查询100条。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/mosmservice/v1/resources/alarmstatus`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resIds
    required    string    query    待查询资源对应的resId列表（列表长度不超过100）
  --resType
    required    string    query    待查询的资源类型
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowResourceStatus --cli-profile=profileName --resIds=value --resType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务暂无内置错误码数据。
