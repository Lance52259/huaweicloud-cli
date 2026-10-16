# UpgradeSrKernelVersion

StarRocks内核版本升级。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/db-upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    StarRocks实例ID，严格匹配UUID规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，且长度为36个字符。
    
    **默认值**：
    
    不涉及。
  --delay
    optional    boolean    body    **参数解释**：
    是否延时升级。
    
    **约束限制**：
    不涉及
    
    **取值范围**：
    - true
    - false
    
    **默认取值**：
    false。
  --is_skip_validate
    optional    boolean    body    **参数解释**：
    是否跳过升级校验。
    
    **约束限制**：
    不涉及
    
    **取值范围**：
    - true
    - false
    
    **默认取值**：
    false。
```

## 请求示例

1. 执行 `hcloud GaussDB UpgradeSrKernelVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpgradeSrKernelVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delay": true,
    "is_skip_validate": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpgradeSrKernelVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    升级工作流ID。
    
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "job_id"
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
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
