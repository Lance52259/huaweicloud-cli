# ListPlugins

查询插件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/plugins`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --code
    optional    string    query    **参数解释**：
    插件编码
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
  --name
    optional    string    query    **参数解释**：
    插件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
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

1. 执行 `hcloud HSS ListPlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPlugins --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "code": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].code
    string    **参数解释**：
    插件编码
    **取值范围**:
    不涉及
  data_list.[N].name
    string    **参数解释**：
    插件名称
    **取值范围**:
    不涉及
  data_list.[N].description
    string    **参数解释**：
    插件的描述信息
    **取值范围**:
    不涉及
  data_list.[N].tags.[N]
    array<string>    **参数解释**：
    插件标签信息
    **取值范围**:
    不涉及
  data_list.[N].installed_attachment_num
    integer    **参数解释**：
    已安装插件的主机数量
    **取值范围**:
    不涉及
  data_list.[N].uninstall_attachment_num
    integer    **参数解释**：
    未安装插件的主机数量，包括插件状态为未安装、安装中与安装失败的主机
    **取值范围**:
    不涉及
  data_list.[N].max_cpu_limit
    integer    **参数解释**：
    此种类型的插件包中，运行插件所需单核CPU(0-100%)的最大值
    **取值范围**:
    不涉及
  data_list.[N].max_memory_limit
    integer    **参数解释**：
    此种类型的插件包中，运行插件所需内存(MB)的最大值
    **取值范围**:
    不涉及
  data_list.[N].max_size
    string    **参数解释**：
    此种类型的插件包中，插件大小(MB)的最大值
    **取值范围**:
    不涉及
  data_list.[N].display_mode
    integer    **参数解释**：
    插件展示模式
    **取值范围**:
    - 0：插件所有操作功能均支持
    - 1：不支持插件的安装、卸载操作
    - 2：插件所有操作功能均不支持
  total_num
    integer    **参数解释**：
    插件总数
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "code": "ndr_plugin_xxx",
      "description": "NDR流量检测插件",
      "display_mode": 1,
      "installed_attachment_num": 1,
      "max_cpu_limit": 5,
      "max_memory_limit": 50,
      "max_size": "49.02",
      "name": "NDR流量检测",
      "tags": [
        "流量检测"
      ],
      "uninstall_attachment_num": 1
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
