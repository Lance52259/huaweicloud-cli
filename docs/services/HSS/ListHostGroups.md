# ListHostGroups

查询服务器组列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/host-management/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --group_name
    optional    string    query    **参数解释**:
    服务器组名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListHostGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListHostGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].group_id
    string    **参数解释**:
    主机所属服务器组的唯一标识ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].group_name
    string    **参数解释**:
    服务器组名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].host_num
    integer    **参数解释**:
    影响主机数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].risk_host_num
    integer    **参数解释**:
    有风险服务器数
    **取值范围**:
    0到2147483647
  data_list.[N].unprotect_host_num
    integer    **参数解释**:
    未防护服务器数
    **取值范围**:
    0到2147483647
  data_list.[N].host_id_list.[N]
    array<string>    **参数解释**:
    服务器ID列表
    **取值范围**:
    不涉及
  data_list.[N].is_outside
    boolean    **参数解释**:
    是否是线下数据中心服务器组
    **取值范围**:
    true或者false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "group_id": "fcf8097f-2b6e-3eab-89cb-62d125ad6417",
      "group_name": "test",
      "host_id_list": [
        "xxx"
      ],
      "host_num": 0,
      "is_outside": true,
      "risk_host_num": 0,
      "unprotect_host_num": 0
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
