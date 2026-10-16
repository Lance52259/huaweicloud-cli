# ListConfigurationApplyHistories

查询参数组应用历史

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/apply-histories`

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
  --config_id
    required    string    path    **参数解释**：
    
    参数组ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。默认为10，不能为负数，最小值为1，最大值为100。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    [1, 100]
    
    **默认取值**：
    
    10
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    大于等于0
    
    **默认取值**：
    
    0
```

## 请求示例

1. 执行 `hcloud RDS ListConfigurationApplyHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListConfigurationApplyHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListConfigurationApplyHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "apply_result": "SUCCESS",
      "apply_time": "2025-08-05T11:11:50+0000",
      "error_code": "",
      "instance_id": "3b197204c9f8421690f2e671ee73a8a2in01",
      "instance_name": "hyq-create-meduim"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
