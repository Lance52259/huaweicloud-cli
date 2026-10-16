# CreateBinlogMerge

合并Binlog

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/packlog`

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
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    integer    body    **参数解释**：
    
    查询结束时间，格式为Unix时间戳，单位为毫秒。
    
    **约束限制**：
    
    结束时间需晚于开始时间。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --start_time
    required    integer    body    **参数解释**：
    
    查询开始时间，格式为Unix时间戳，单位为毫秒。
    
    **约束限制**：
    
    开始时间需早于结束时间。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. 执行 `hcloud RDS CreateBinlogMerge --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateBinlogMerge --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": 1,
    "start_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreateBinlogMerge --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "a9a19e6c-4e3a-4c7e-9e1d-6f8b2c5d7e9f"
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
