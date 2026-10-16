# BatchResizeFlavor

批量变更实例规格

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/batch/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    **默认取值**：
    
    en-us。
  --instance_ids.[N]
    required    array<string>    body    **参数解释**： 
    
    实例ID列表。 
    
    **约束限制**：
    
    一次最多下发10个实例。 
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**： 
    
    不涉及。
  --spec_code
    required    string    body    **参数解释**：
    
    资源规格编码。
    
    **约束限制**： 
    
    不涉及。 
    
    **取值范围**：
    
    不涉及。 
    
    **默认取值**： 
    
    不涉及。
  --auto_pay
    optional    boolean    body    **参数解释**：
    
    变更包周期实例的规格时可指定，表示是否自动从客户的账户中支付。
    
    **约束限制**： 
    
    不涉及。 
    
    **取值范围**：
    
    不涉及。 
    
    **默认取值**： 
    
    false
  --delay
    optional    boolean    body    **参数解释**：
    
    是否进行定时规格变更。
    
    **约束限制**： 
    
    不涉及。 
    
    **取值范围**：
    
    不涉及。 
    
    **默认取值**： 
    
    false
  --occupy_ip
    optional    boolean    body    **参数解释**：
    
    表示是否占用ip进行规格变更。
    
    **约束限制**： 
    
    不涉及。 
    
    **取值范围**：
    
    不涉及。 
    
    **默认取值**： 
    
    true
```

## 请求示例

1. 执行 `hcloud RDS BatchResizeFlavor --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS BatchResizeFlavor --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_pay": true,
    "delay": true,
    "instance_ids": [
      {}
    ],
    "occupy_ip": true,
    "spec_code": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS BatchResizeFlavor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "19d29efc-926b-450d-aeff-83a1268f56ff"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
