# ExpandGaussMySqlProxy

扩容数据库代理节点的数量。
DeC专属云账号暂不支持数据库代理。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/enlarge`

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
    required    string    path    实例ID，严格匹配UUID规则。
  --node_num
    required    integer    body    proxy节点扩容操作需要扩容的节点数。
    
    扩容的节点数的取值范围：1~30之间的整数。
    
    限制条件：该实例的proxy节点的总数量小于等于32。
  --proxy_id
    optional    string    body    数据库代理ID。
    
    如果实例只开启了一个代理，可不传该参数；如果实例开启了多个代理，则必须指定一个数据库代理，扩容新的代理节点。
  --proxy_nodes_az_list.[N]
    optional    array<string>    body    **参数解释**：
    
    数据库代理节点的可用区设置。
    
    **约束限制**：
    
    不传该字段，代理节点可用区将随机设置，优先与数据库节点可用区保持一致；传入该字段，代理节点将设置在指定可用区。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ExpandGaussMySqlProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ExpandGaussMySqlProxy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "node_num": 1,
    "proxy_id": "value",
    "proxy_nodes_az_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ExpandGaussMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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
