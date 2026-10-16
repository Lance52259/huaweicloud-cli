# ListDictionaries

获取字典列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/dictionaries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_code
    required    string    query    **参数解释**:
    字典分组
    **约束限制**:
    不涉及
    **取值范围**:
    - featureSwitch： 页面特性开关。
    
    **默认取值**:
    不涉及
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --code
    optional    string    query    **参数解释**:
    字典项编码，group_code下字典项编码不重复
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    
    **默认取值**:
    不涉及
  --scene
    optional    string    query    **参数解释**:
    使用场景（如果没有区分可以忽略）
    **约束限制**:
    不涉及
    **取值范围**:
    - hws： 国内站。
    - hec-hk：国际站。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListDictionaries --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListDictionaries --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "code": "value",
    "group_code": "value",
    "limit": 1,
    "offset": 1,
    "scene": "value"
  }
}
```

```bash
hcloud HSS ListDictionaries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].code
    string    **参数解释**：
    字典编码
    **取值范围**：
    字符长度1-256位
  data_list.[N].value
    string    **参数解释**：
    字典值（单个值）
    **取值范围**：
    字符长度1-65535位
  data_list.[N].values.[N]
    array<string>    **参数解释**：
    字典值（多个值）
    **取值范围**：
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "code": "cmw-zookeeper-ndr-02",
      "value": "[{ccc}]",
      "values": [
        "47D7D20274DB309495ADFBC7A74FA8AB",
        "47D7D20274DB309495ADFBC7A74FA8AB"
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
