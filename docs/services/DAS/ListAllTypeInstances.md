# ListAllTypeInstances

查询所有类型实例列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/all-type-instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cur_page
    optional    integer    query    页码
  --engine_type
    optional    string    query    数据库引擎类型
  --id
    optional    string    query    实例ID
  --name
    optional    string    query    实例名称
  --network_type
    optional    string    query    数据库来源类型
  --per_page
    optional    integer    query    每页记录数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListAllTypeInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListAllTypeInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "engine_type": "value",
    "id": "value",
    "name": "value",
    "network_type": "value",
    "per_page": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListAllTypeInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID
  instances.[N].name
    string    实例名称
  instances.[N].status
    string    实例状态
  instances.[N].type
    string    实例类型
  instances.[N].enterprise_project_id
    string    企业项目ID
  instances.[N].engine_type
    string    数据库引擎类型
  instances.[N].engine_version
    string    实例引擎版本
  instances.[N].port
    string    实例引擎端口
  instances.[N].region
    string    区域
  instances.[N].nodes.[N].id
    string    节点ID
  instances.[N].nodes.[N].name
    string    节点名称
  instances.[N].nodes.[N].status
    string    节点状态
  instances.[N].nodes.[N].role
    string    节点角色
  instances.[N].nodes.[N].private_ip
    string    节点私有IP
  instances.[N].nodes.[N].public_ip
    string    节点公共IP
  instances.[N].nodes.[N].group_id
    string    节点组ID
  instances.[N].nodes.[N].group_name
    string    节点组名称
  instances.[N].network_type
    string    数据库来源类型
  instances.[N].related_instance.[N].id
    string    实例ID
  instances.[N].related_instance.[N].type
    string    实例类型
  instances.[N].related_instance.[N].name
    string    实例名称
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
