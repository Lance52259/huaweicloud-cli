# ShowGaussMySqlProxyFlavors

查询数据库代理规格信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/flavors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --proxy_id
    optional    string    query    数据代理的ID, 规格变更场景需要传该参数，过滤掉无法变更的目标规格
  --query_type
    optional    string    query    查询的场景
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowGaussMySqlProxyFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlProxyFlavors --skeleton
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
    "proxy_id": "value",
    "query_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowGaussMySqlProxyFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "proxy_flavor_groups": {
    "group_type": "X86",
    "proxy_flavors": {
      "az_status": {
        "az1": "normal"
      },
      "db_type": "Proxy",
      "id": "19be4c5d-d363-3342-bdbc-0dd9dbf7fafe",
      "ram": 4,
      "spec_code": "gaussdb.proxy.large.x86.2",
      "vcpus": 2
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
