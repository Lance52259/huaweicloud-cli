# DeleteDataclassType

删除数据类类型

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/types`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass_id
    required    string    path    数据类的唯一ID
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --ids.[N]
    required    array<string>    body    删除ids
  --is_delete
    required    boolean    body    是否删除，true删除，false不删除
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster DeleteDataclassType/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster DeleteDataclassType/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ids": [
      {}
    ],
    "is_delete": false
  },
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster DeleteDataclassType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].type
    string    关联资源类型,DPE,ALERT_RULE,DATAOBJECT
  [N].count
    integer    关联数
  [N].detail_url
    string    关联资源链接
  [N].data.[N].name
    string    关联项名称
  [N].data.[N].id
    string    关联项id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "count": 1,
    "data": [
      {
        "id": "3434345456wdg243adfg3w4rts",
        "name": "name"
      }
    ],
    "detail_url": "",
    "type": "DPE"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
