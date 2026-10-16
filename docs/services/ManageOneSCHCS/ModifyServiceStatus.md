# ModifyServiceStatus

'修改自定义服务目录下服务显示或隐藏'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X PUT "https://{endpoint}/rest/product/v3.0/services/status/ecs"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/product/v3.0/services/status/{{service_type}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --service_type
    required    string    path    endpoint ID
  --status
    required    boolean    body    修改服务状态，true为显示，false为隐藏
  --vdc_id
    required    string    body    vdc id
```

## 请求示例

```bash
hcloud ManageOneSCHCS ModifyServiceStatus --cli-profile=profileName --service_type=value --status=true --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
