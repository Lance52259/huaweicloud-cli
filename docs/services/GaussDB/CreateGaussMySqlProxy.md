# CreateGaussMySqlProxy

开启数据库代理，只支持ELB模式。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy`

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
  --flavor_ref
    required    string    body    代理规格码。
  --node_num
    required    integer    body    代理实例节点数，取值整数2-32。
  --new_node_auto_add_status
    optional    string    body    是否开启新增节点自动加入该Proxy。如果需要设置是否开启新增节点自动加入该Proxy，请联系客服人员添加白名单，加入白名单后，方可输入该字段。
    
    取值范围：
    - ON：开启。
    - OFF：关闭。
  --new_node_weight
    optional    integer    body    新增节点的读权重：
      
    - 如果路由模式为0，新增节点自动加入为ON，取值为0~1000。
    - 如果路由模式不为0或新增节点自动加入为OFF，则可不输入读权重。
  --nodes_read_weight.[N].id
    optional    string    body    数据库节点ID。
  --nodes_read_weight.[N].weight
    optional    integer    body    权重。取值范围：0~1000。
  --proxy_ip
    optional    string    body    **参数解释**： 
    
    数据库代理IP，获取方法如下。
    - 用户自定义代理IP时，由用户自定义传入。
    - 用户不指定代理IP时，随机在指定子网下生成的IPV4地址。
    
    **约束限制**：
    
    指定子网下的可用IP，获取方法如下：
    登录TaurusDB的控制台界面，单击实例名称，进入实例详情页面，在该页面单击数据库代理，新增代理，查看已使用IP地址，查找指定子网下未被使用的IP。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --proxy_mode
    optional    string    body    代理实例类型。默认类型为readwrite。
  --proxy_name
    optional    string    body    代理实例名称。用于表示实例的名称，同一租户下，同类型的实例名可重名。
    
    取值范围：最小为4个字符，最大为64个字符且不超过64个字节（注意：一个中文字符占用3个字节），必须以字母或中文开头，区分大小写，可以包含字母、数字、中划线、下划线或中文，不能包含其他特殊字符。
  --proxy_nodes_az_list.[N]
    optional    array<string>    body    **参数解释**：
    
    数据库代理节点的可用区设置。
    
    **约束限制**：
    
    不传该字段，代理节点可用区将随机设置，优先与数据库节点可用区保持一致；传入该字段，代理节点将设置在指定可用区。
  --route_mode
    optional    integer    body    数据库代理路由模式，默认为权重负载模式。
    
    取值范围:
    - 0，表示权重负载模式;
    - 1，表示负载均衡模式（数据库主节点不接受读请求）；
    - 2，表示负载均衡模式（数据库主节点接受读请求）。
  --subnet_id
    optional    string    body    数据库VPC下的子网ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateGaussMySqlProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlProxy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "flavor_ref": "value",
    "new_node_auto_add_status": "value",
    "new_node_weight": 1,
    "node_num": 1,
    "nodes_read_weight": [
      {
        "id": "value",
        "weight": 1
      }
    ],
    "proxy_ip": "value",
    "proxy_mode": "value",
    "proxy_name": "value",
    "proxy_nodes_az_list": [
      {}
    ],
    "route_mode": 1,
    "subnet_id": "value"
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
hcloud GaussDB CreateGaussMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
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
