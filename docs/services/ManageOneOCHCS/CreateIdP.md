# CreateIdP

删除身份提供商信息。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /mo/api/moauth/v1/idps/{{name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    path    身份提供源名称
  --description
    optional    string    body    描述。
  --expandParam.idpScope
    optional    string    body    管理侧或者租户侧，枚举值为tenant（租户侧），management（管理侧）。
  --expandParam.isDefaultRedirect
    optional    boolean    body    是否默认跳转。
  --parameters
    optional    string    body    参数。
  --policies
    optional    string    body    策略。
  --protocol
    optional    string    body    协议。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateIdP --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateIdP --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "expandParam": {
      "idpScope": "value",
      "isDefaultRedirect": true
    },
    "parameters": "value",
    "policies": "value",
    "protocol": "value"
  },
  "path": {
    "name": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateIdP --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
