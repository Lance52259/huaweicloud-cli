# ModifyRoute

修改路由信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{ "protocols": ["http"],"methods": ["GET"],"hosts": [ "GET",],"paths": ["http"],"regexPriority": 222,"stripPath": true,"preserveHost": true,"serviceId": "123456666"}" -X PATCH "https://{endpoint}/silvan/rest/v1.0/routes/65321654"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PATCH /silvan/rest/v1.0/routes/{{route_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --route_id
    required    string    path    路由id。
  --hosts.[N]
    required    array<string>    body    与此route匹配的域名列表，methods、hosts、paths这三个字段至少有一项不能为空。
  --methods.[N]
    required    array<string>    body    此route匹配的请求方法列表，methods、hosts、paths这三个字段至少有一项不能为空。
  --paths.[N]
    required    array<string>    body    与此route匹配的路径列表，methods、hosts、paths这三个字段至少有一项不能为空。
  --preserve_host
    required    boolean    body    预留字段，当前未使用。
  --protocols.[N]
    required    array<string>    body    此route允许的请求的协议列表，包括http和https。
  --regex_priority
    required    integer    body    预留字段，当前未使用。
  --service.id
    required    string    body    服务id，相同id不能重复添加，由大小写英文字符、数字、“-”组成，长度范围1~36。
  --strip_path
    required    boolean    body    预留字段，当前未使用。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyRoute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyRoute --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hosts": [
      {}
    ],
    "methods": [
      {}
    ],
    "paths": [
      {}
    ],
    "preserve_host": true,
    "protocols": [
      {}
    ],
    "regex_priority": 1,
    "service": {
      "id": "value"
    },
    "strip_path": true
  },
  "path": {
    "route_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyRoute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "ae53160f-a24a-4e20-829b-fc74514c8441"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
