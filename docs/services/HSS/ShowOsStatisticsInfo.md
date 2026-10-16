# ShowOsStatisticsInfo

资产管理-概览-资产状态-操作系统统计信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/overview/status/os`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
```

## 请求示例

```bash
hcloud HSS ShowOsStatisticsInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  win_num
    integer    win_num
  linux_num
    integer    linux_num
  os_list.[N].os_name
    string    os_name
  os_list.[N].os_type
    string    os_type
  os_list.[N].number
    integer    os_number
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "linux_num": 43,
  "os_list": [
    {
      "number": 5,
      "os_name": "CentOS",
      "os_type": "Linux"
    },
    {
      "number": 1,
      "os_name": "Debian",
      "os_type": "Linux"
    },
    {
      "number": 17,
      "os_name": "EulerOS",
      "os_type": "Linux"
    },
    {
      "number": 15,
      "os_name": "HCE",
      "os_type": "Linux"
    },
    {
      "number": 1,
      "os_name": "HCE OS",
      "os_type": "Linux"
    },
    {
      "number": 3,
      "os_name": "Kylin Linux Advanced Server",
      "os_type": "Linux"
    },
    {
      "number": 1,
      "os_name": "Ubuntu",
      "os_type": "Linux"
    },
    {
      "number": 4,
      "os_name": "Windows 10",
      "os_type": "Windows"
    },
    {
      "number": 3,
      "os_name": "Windows Server 2012 R2",
      "os_type": "Windows"
    },
    {
      "number": 8,
      "os_name": "Windows Server 2016",
      "os_type": "Windows"
    }
  ],
  "win_num": 15
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
