# DeleteClusterNodes

删除空闲节点。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/nodes/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --node_list.[N]
    required    array<string>    body    **参数解释**：
    空闲节点ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --operate_type
    required    string    body    **参数解释**：
    操作类型，一般传delete即可。
    **约束限制**：
    不涉及。
    **取值范围**：
    clear：清理创建失败的空闲节点
    delete：删除空闲节点
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS DeleteClusterNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS DeleteClusterNodes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "operate_type": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS DeleteClusterNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "error_code": "DWS.0000",
  "error_msg": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
