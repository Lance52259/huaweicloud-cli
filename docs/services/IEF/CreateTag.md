# CreateTag

为资源添加标签。
一个资源上最多有20个标签。
此接口为幂等接口，创建时，如果创建的标签已经存在（key相同），则覆盖。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型
    1.	ief-edge_node
    2.	ief-deployment
    3.	ief-application
    4.	ief-device
  --tag.key
    optional    string    body    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  --tag.value
    optional    string    body    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
```

## 请求示例

1. 执行 `hcloud IEF CreateTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tag": {
      "key": "value",
      "value": "value"
    }
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud IEF CreateTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
