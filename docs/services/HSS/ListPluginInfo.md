# ListPluginInfo

查询插件详情。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/plugins/code/{{code}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --code
    required    string    path    **参数解释**：
    插件编码
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --agent_version
    optional    string    query    **参数解释**：
    agent版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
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
  --plugin_arch
    optional    string    query    **参数解释**：
    插件架构
    **约束限制**:
    不涉及
    **取值范围**:
    - x86_64：X86架构
    - arm：ARM架构
    
    **默认取值**:
    不涉及
  --plugin_os_type
    optional    string    query    **参数解释**：
    插件支持的操作系统类型
    **约束限制**:
    不涉及
    **取值范围**:
    - Linux：Linux操作系统
    - Windows：Windows操作系统
    
    **默认取值**:
    不涉及  |
  --plugin_version
    optional    string    query    **参数解释**：
    插件版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListPluginInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPluginInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "code": "value",
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "plugin_arch": "value",
    "plugin_os_type": "value",
    "plugin_version": "value"
  }
}
```

```bash
hcloud HSS ListPluginInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].name
    string    **参数解释**：
    插件名称
    **取值范围**:
    不涉及
  data_list.[N].id
    string    **参数解释**：
    插件id
    **取值范围**:
    不涉及
  data_list.[N].version
    string    **参数解释**：
    插件版本
    **取值范围**:
    不涉及
  data_list.[N].agent_version
    string    **参数解释**：
    插件支持的最低Agent版本
    **取值范围**:
    不涉及
  data_list.[N].arch
    string    **参数解释**：
    插件架构
    **取值范围**:
    - x86_64：X86架构
    - arm：ARM架构
  data_list.[N].os_type
    string    **参数解释**：
    插件支持的操作系统类型
    **取值范围**:
    - Linux：Linux操作系统
    - Windows：Windows操作系统
  data_list.[N].version_description
    string    **参数解释**：
    插件版本信息描述
    **取值范围**:
    不涉及
  data_list.[N].size
    string    **参数解释**：
    插件安装包大小(MB)
    **取值范围**:
    不涉及
  data_list.[N].cpu_limit
    integer    **参数解释**：
    运行插件所需单核CPU(0-100%)
    **取值范围**:
    不涉及
  data_list.[N].memory_limit
    integer    **参数解释**：
    运行插件所需内存(MB)
    **取值范围**:
    不涉及
  data_list.[N].update_time
    integer    **参数解释**：
    插件更新时间
    **取值范围**:
    不涉及
  total_num
    integer    **参数解释**：
    总数
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_version": "1.0.0",
      "arch": "x86_64",
      "cpu_limit": 5,
      "id": "cf1a93c1-4565-4187-9c99-xxxx",
      "memory_limit": 50,
      "name": "NDR流量检测",
      "os_type": "Linux",
      "size": "49.02",
      "update_time": 1758697255744,
      "version": "1.0.0"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
