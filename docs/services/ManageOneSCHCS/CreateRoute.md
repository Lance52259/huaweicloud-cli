# CreateRoute

新增路由信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"protocols": ["http"],"methods": ["PUT"],"regexPriority": 222,"serviceId": "123456666"}" -X POST "https://{endpoint}/silvan/rest/v1.0/routes"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /silvan/rest/v1.0/routes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --protocols.[N]
    required    array<string>    body    此route允许的请求的协议列表，包括http和https。
  --service.id
    required    string    body    服务id，相同id不能重复添加，由大小写英文字符、数字、“-”组成，长度范围1~36。
  --hosts.[N]
    optional    array<string>    body    与此route匹配的域名列表，methods、hosts、paths这三个字段至少有一项不能为空。
  --methods.[N]
    optional    array<string>    body    此route匹配的请求方法列表，methods、hosts、paths这三个字段至少有一项不能为空。
  --paths.[N]
    optional    array<string>    body    与此route匹配的路径列表，methods、hosts、paths这三个字段至少有一项不能为空。
  --preserve_host
    optional    boolean    body    预留字段，当前未使用。
  --regex_priority
    optional    integer    body    预留字段，当前未使用。
  --strip_path
    optional    boolean    body    预留字段，当前未使用。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateRoute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateRoute --skeleton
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
  }
}
```

```bash
hcloud ManageOneSCHCS CreateRoute --cli-profile=profileName --cli-jsonInput=request.json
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
