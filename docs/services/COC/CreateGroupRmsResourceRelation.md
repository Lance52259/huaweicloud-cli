# CreateGroupRmsResourceRelation

创建分组资源关联。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/group-resource-relations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cmdb_resource_id_list.[N]
    required    array<string>    body    **参数解释：**
    CloudCMDB分配的RMS资源uuid列表。
    **取值范围：**
    不涉及。
  --group_id
    required    string    body    **参数解释：**
    CloudCMDB分配的分组uuid。
    **取值范围：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateGroupRmsResourceRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateGroupRmsResourceRelation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cmdb_resource_id_list": [
      {}
    ],
    "group_id": "group"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateGroupRmsResourceRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的uuid。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "687e0526705dd42025d328d8"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
