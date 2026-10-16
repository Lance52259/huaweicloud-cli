# ShowScanStatus

查询手动检测状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/host-management/{{host_id}}/scan-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**：
    主机ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --type
    required    string    query    **参数解释**：
    手动检测的功能
    **约束限制**：
    不涉及
    **取值范围**：
    - pwd：弱口令检测
    
    **默认取值**：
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
```

## 请求示例

```bash
hcloud HSS ShowScanStatus --cli-profile=profileName --project_id=value --host_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scan_status
    string    **参数解释**：
    手动检测状态
    **取值范围**：
    - neverscan：无扫描任务
    - scanning：扫描中
    - scaned：扫描完成
    - failed：扫描失败
    - over_time：扫描超时（扫描时间超过30分钟）
    - longscanning：扫描超时（扫描时间超过60分钟）
  scaned_time
    integer    **参数解释**：
    检测完成时间
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scan_status": "scaned",
  "scaned_time": 1663851554917
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
