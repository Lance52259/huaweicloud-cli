# CreateRdSforMySqlProxy

开启数据库代理。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --flavor_ref
    required    string    body    数据库代理规格码。
    
        - 当局点支持主备模式数据库代理时，该字段不生效。
        - 当局点支持集群模式数据库代理时，该字段请参考查询数据库代理规格信息接口返回体中，[规格信息]中的code字段。
  --node_num
    required    integer    body    数据库代理节点数量。
    
        - 当局点支持主备模式数据库代理时，请设置该字段为固定值2。
        - 当局点支持集群模式数据库代理时，该字段最小值为2，最大值请参考查询数据库代理信息列表接口返回体中，[数据库代理信息列表]中的max_proxy_node_num字段值。
  --nodes_read_weight.[N].instance_id
    required    string    body    数据库实例ID。
  --nodes_read_weight.[N].weight
    required    integer    body    数据库代理读权重。
  --proxy_mode
    optional    string    body    数据库代理读写模式。
    取值范围:
        readwrite：读写模式。
        readonly：只读模式。
  --proxy_name
    optional    string    body    数据库代理名称。用于表示实例的名称，同一租户下，同类型的实例名可重名。
    
    取值范围：最小长度为4个字符，最大不超过64个字节，以字母或中文字符开头，只能包含字母、数字、中划线、下划线、英文句号和中文。
    
    当不选择该参数或局点仅支持主备模式数据库代理时，将随机生成名称。
  --route_mode
    optional    integer    body    数据库代理路由模式。
    取值范围:
        0：表示权重负载模式。
        1：表示负载均衡模式（数据库主节点不接受读请求）。
        2：表示负载均衡模式（数据库主节点接受读请求）。
    
        - 如需使用负载均衡模式，请联系客服申请
  --subnet_id
    optional    string    body    数据库VPC下的子网ID。
    取值范围为该实例所在VPC下的所有子网ID。
    
        - 如需使用该参数，请联系客服申请。
        - 获取子网ID请参考[创建VPC和子网](https://support.huaweicloud.com/api-cce/cce_02_0100.html)
```

## 请求示例

1. 执行 `hcloud RDS CreateRdSforMySqlProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateRdSforMySqlProxy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flavor_ref": "value",
    "node_num": 1,
    "nodes_read_weight": [
      {
        "instance_id": "value",
        "weight": 1
      }
    ],
    "proxy_mode": "value",
    "proxy_name": "value",
    "route_mode": 1,
    "subnet_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateRdSforMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "09908118-8e32-4742-982a-7be194f59e1d"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
