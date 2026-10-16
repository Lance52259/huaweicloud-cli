# ShowHotInformation

返回标题，更新时间，资讯级别。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/overview/hot/information`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud HSS ShowHotInformation --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.title
    string    **参数解释**:
    标题
    **取值范围**:
    字符长度0-256位
  data_list.update_time
    integer    **参数解释**:
    更新时间
    **取值范围**:
    最小值0，最大值4071095999000
  data_list.severity_level
    string    **参数解释**:
    级别
    **取值范围**:
    字符长度0-32位
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": {
    "severity_level": "Critical",
    "title": "微软2025年7月份月度安全漏洞预警",
    "update_time": 1751990400000
  },
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
