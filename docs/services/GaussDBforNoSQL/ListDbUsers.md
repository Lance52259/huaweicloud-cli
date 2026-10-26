# ListDbUsers

获取Redis数据库账号列表和详情。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redis/instances/{{instance_id}}/db-users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --limit
    optional    integer    query    查询个数上限值。
    
    - 取值范围：1~100。
    - 不传该参数时，默认查询前100条信息。
  --name
    optional    string    query    数据库账号名。若传此参数，则查询指定账号的信息，否则返回所有数据库账号信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    
      - 从第一条数据偏移offset条数据后开始查询，默认为0。
      - 取值必须为数字，且不能为负数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL ListDbUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListDbUsers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL ListDbUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].name
    string    账号名称。
    
    小于36个字符，以字母开头，仅包含数字、字母、中划线、下划线。
  users.[N].type
    string    账号类型。
    
    - rwuser：管理员用户
    - acluser：普通用户
  users.[N].privilege
    string    账号权限。
    
    - 取值"ReadOnly"：账号为只读权限；
    - 取值"ReadWrite"：账号为读写权限。
  users.[N].databases.[N]
    array<string>    账号已授权的数据库名称列表。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "users": [
    {
      "databases": [
        "1",
        "2"
      ],
      "name": "db_user1",
      "privilege": "ReadWrite",
      "type": "rwuser"
    },
    {
      "databases": [
        "1",
        "2"
      ],
      "name": "db_user2",
      "privilege": "ReadWrite",
      "type": "acluser"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
