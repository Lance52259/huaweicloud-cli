# ShowAntivirusStatistic

查询病毒查杀统计信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/statistic`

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
hcloud HSS ShowAntivirusStatistic --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_malware_num
    integer    **参数解释**：
    病毒总数
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  malware_host_num
    integer    **参数解释**:
    影响主机数量
    **取值范围**:
    最小值0，最大值2147483647
  total_task_num
    integer    **参数解释**：
    累计扫描任务数
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  scanning_task_num
    integer    **参数解释**：
    运行中任务数
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  latest_scan_time
    integer    **参数解释**：
    启动时间
    **取值范围**：
    最小值0，最大值9223372036854775807；时间格式：毫秒级时间戳（UTC时区，从1970-01-01 00:00:00开始计算）；单位：ms
  scan_type
    string    **参数解释**：
    任务类型
    **取值范围**：
    包含如下:
      - quick ：快速扫描
      - full : 全盘扫描
      - custom : 自定义扫描
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "latest_scan_time": 1737533133178,
  "malware_host_num": 9,
  "scan_type": "quick",
  "scanning_task_num": 0,
  "total_malware_num": 118,
  "total_task_num": 130
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
