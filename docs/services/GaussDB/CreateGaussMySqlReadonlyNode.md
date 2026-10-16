# CreateGaussMySqlReadonlyNode

创建只读节点。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/enlarge`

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
  --priorities.[N]
    required    array<integer>    body    指定创建的只读节点故障倒换优先级。
    
    故障倒换优先级的取值范围为1~16，数字越小，优先级越大，即故障倒换时，主节点会优先倒换到优先级高的只读节点上，优先级相同的只读节点选为主节点的概率相同。最多支持9个只读节点设置故障倒换优先级，超过9个的只读节点优先级默认为-1，表示不会参与倒换。可通过修改节点的故障倒换优先级来进行调整。
  --availability_zones.[N]
    optional    array<string>    body    可用区。可指定可用区创建只读节点，不传该参数时默认为自动选择可用区。
    
    调用[查询数据库规格](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlFlavors.html)获取，其中az_status中的key为availability_zone。
    
    注：指定可用区创建只读节点，可能由于资源不足创建失败。
  --charge_mode
    optional    string    body    **参数解释**：   
    
    计费模式。
    
    **约束限制**：
    
    仅当实例为包年/包月实例时生效。
    
    **取值范围**：
    
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
    
    **默认取值**：
    
    prePaid。
  --is_auto_pay
    optional    string    body    创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    - true，为自动支付，默认该方式。
    - false，为手动支付。
```

## 请求示例

1. 执行 `hcloud GaussDB CreateGaussMySqlReadonlyNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateGaussMySqlReadonlyNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zones": [
      {}
    ],
    "charge_mode": "value",
    "is_auto_pay": "value",
    "priorities": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateGaussMySqlReadonlyNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  instance_id
    string    实例ID。
  node_names.[N]
    array<string>    节点名称列表。
  job_id
    string    创建只读节点的任务ID。
    
    仅创建按需只读节点时会返回该参数。
  order_id
    string    订单号，创建包年包月只读节点时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "instance_id": "ba62a0b83a1b42bfab275829d86ac0fdin07",
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d",
  "node_names": [
    "gauss-ccf5_node03",
    "gauss-ccf5_node04"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
