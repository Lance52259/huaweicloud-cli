# ExecuteOperateRegion

'激活、去激活region'
curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: {Token Value}" -d "{'active' : {'active' : true|false}}" -X POST "https://{endpoint}/silvan/rest/v1.0/regions/cn-global-1/action"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/regions/{{id}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn，默认为zh-cn
  --id
    required    string    path    需要操作的region对应的id，由“*”或者大小写英文字符、数字、“-”组成，长度范围1~50
  --active.active
    optional    boolean    body    是否激活region，激活为true，去激活为false
```

## 请求示例

```bash
hcloud ManageOneSCHCS ExecuteOperateRegion --cli-profile=profileName --id=value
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
