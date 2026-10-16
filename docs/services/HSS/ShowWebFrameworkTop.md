# ShowWebFrameworkTop

资产管理-概览-Web框架Top。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/overview/statistics/top/web-framework`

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
hcloud HSS ShowWebFrameworkTop --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    TOP5总数
    **取值范围**:
    取值0-5位
  data_list.[N].name
    string    **参数解释**:
    名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_num
    integer    **参数解释**:
    主机数量
    **取值范围**:
    取值0-2147483647位
  data_list.[N].percentage
    integer    **参数解释**:
     主机占用百分比
     **取值范围**:
     取值0-100位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_num": 21,
      "name": "fastjson-1.2.83.jar",
      "percentage": 12
    },
    {
      "host_num": 4,
      "name": "jackson-databind-2.13.5.jar",
      "percentage": 2
    },
    {
      "host_num": 4,
      "name": "jackson-databind-2.15.0.jar",
      "percentage": 2
    },
    {
      "host_num": 3,
      "name": "jackson-databind-2.15.2.jar",
      "percentage": 1
    },
    {
      "host_num": 3,
      "name": "spring-core-5.3.31.jar",
      "percentage": 1
    }
  ],
  "total_num": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
