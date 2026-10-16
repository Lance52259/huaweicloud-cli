# ShowAppHistory

查询应用的繁忙度。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/app-history`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --time
    required    string    query    时间，合法取值：last1h,last1d,last7d,last1M
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowAppHistory --cli-profile=profileName --application_id=value --time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "00000000",
  "resultData": [
    {
      "id": "8DD7A8D55BE137A6974F5781617B514E",
      "layer": "virtual",
      "metricInfo": {
        "business": [
          {
            "timestamp": "1587984000000",
            "timestampStr": "2020-04-27 18:40:00",
            "value": "13.0"
          },
          {
            "timestamp": "1587984300000",
            "timestampStr": "2020-04-27 18:45:00",
            "value": "12.8"
          }
        ],
        "health": [
          {
            "timestamp": "1587984000000",
            "timestampStr": "2020-04-27 18:40:00",
            "value": null
          },
          {
            "timestamp": "1587984300000",
            "timestampStr": "2020-04-27 18:45:00",
            "value": "75.0"
          }
        ]
      },
      "name": "部署演示"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
