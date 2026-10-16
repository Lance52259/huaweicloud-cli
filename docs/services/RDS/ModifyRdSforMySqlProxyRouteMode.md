# ModifyRdSforMySqlProxyRouteMode

设置读写分离路由模式。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/route-mode`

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
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
  --master_weight
    required    integer    body    数据库主实例读权重。
        - 当route_mode选择0（权重负载）时，该字段取值范围为0~1000。
        - 当route_mode选择1或2（负载均衡）时，该字段不生效。
  --readonly_instances.[N].instance_id
    required    string    body    数据库实例ID。
  --readonly_instances.[N].weight
    required    integer    body    数据库代理读权重。
  --route_mode
    required    integer    body    数据库代理路由模式。
    取值范围:
        0：表示权重负载模式。
        1：表示负载均衡模式（数据库主实例不接受读请求）。
        2：表示负载均衡模式（数据库主实例接受读请求）。
    
        - 如需使用负载均衡模式，请联系客服申请
```

## 请求示例

1. 执行 `hcloud RDS ModifyRdSforMySqlProxyRouteMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ModifyRdSforMySqlProxyRouteMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "master_weight": 1,
    "readonly_instances": [
      {
        "instance_id": "value",
        "weight": 1
      }
    ],
    "route_mode": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud RDS ModifyRdSforMySqlProxyRouteMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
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
