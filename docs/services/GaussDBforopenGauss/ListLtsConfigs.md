# ListLtsConfigs

查看LTS日志配置信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/logs/lts-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID。只有企业租户时该参数才生效。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --instance_id
    optional    string    query    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --instance_mode
    optional    string    query    **参数解释**:
    实例类型，不传该参数默认查询全部实例类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - Ha 为集中式类型。
    - Independent 为独立部署类型。
    - Combined 为混合部署类型。
    
    **默认取值**:
    不涉及。
  --instance_name
    optional    string    query    **参数解释**:
    实例名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 50]
    **默认取值**:
    50
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为1，limit指定为10，则只展示第2-11条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^31-1]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListLtsConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListLtsConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_mode": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**:
    总记录数。
    **取值范围**:
    不涉及。
  instance_lts_configs.[N].instance
    object    **参数解释**:
    实例基本信息。
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    **参数解释**:
    日志类型。
    **取值范围**:
    - audit_log：审计日志。
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    **参数解释**:
    关联的LTS日志组ID，若enabled为false，表示最近一次关联的LTS日志组ID。
    **取值范围**:
    不涉及。
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    **参数解释**:
    关联的LTS日志流ID，若enabled为false，表示最近一次关联的LTS日志流ID。
    **取值范围**:
    不涉及。
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    **参数解释**:
    关联的LTS日志流是否启用。
    **取值范围**:
    - true：启用。
    - false：关闭。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [],
        "datastore": {
          "type": "gauss-13c7",
          "version": ""
        },
        "enterprise_project_id": "0",
        "frozen_flag": 0,
        "id": "889e005a27254666813a78dba117c0b2in14",
        "mode": "Ha",
        "name": "gauss-13c7",
        "status": "normal"
      },
      "lts_configs": []
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
