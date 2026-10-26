# ListConfigurationApplyHistories

查询参数组应用历史

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{config_id}}/apply-histories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListConfigurationApplyHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListConfigurationApplyHistories --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListConfigurationApplyHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
