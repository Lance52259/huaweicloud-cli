# RegisterCloudServiceNodes

注册云服务节点及监控配置,op_service下的用户才能使用该接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/mosmservice/v1/services/{{serviceId}}/node-monitors`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --serviceId
    required    string    path    服务id,通过调用“查询云服务”接口获取
  --node-monitors.[N].hostIp
    required    string    body    节点ip地址
  --node-monitors.[N].monitorTemplateId
    required    string    body    监控模板id
  --node-monitors.[N].logConfig
    optional    string    body    日志模板
  --node-monitors.[N].macros.[N].macro
    optional    string    body    变量名
  --node-monitors.[N].macros.[N].value
    optional    string    body    变量值
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node-monitors": [
      {
        "hostIp": "value",
        "logConfig": "value",
        "macros": [
          {
            "macro": "value",
            "value": "value"
          }
        ],
        "monitorTemplateId": "value"
      }
    ]
  },
  "path": {
    "serviceId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --cli-profile=profileName --cli-jsonInput=request.json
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
    "hostIp": "127.0.0.1",
    "monitorTemplateId": "os_template",
    "result": true
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
