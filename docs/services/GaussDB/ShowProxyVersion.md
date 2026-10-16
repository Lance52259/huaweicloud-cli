# ShowProxyVersion

查询代理实例小版本

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/{{engine_name}}/proxy-version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --engine_name
    required    string    path    engine
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowProxyVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowProxyVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "engine_name": "value",
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowProxyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current_version
    string    当前代理版本
  latest_version
    string    最新代理版本
  can_upgrade
    boolean    是否能升级
  risk.level
    integer    **参数解释**：
    
    风险级别。
    
    **取值范围**：
    1：一级风险。
  risk.suggest
    string    **参数解释**：
    
    建议升级原因。
    
    **取值范围**：
    
    不涉及。
  risk.influence
    string    **参数解释**：
    
    升级影响。
    
    **取值范围**：
    
    不涉及。
  risk.guidance
    string    **参数解释**：
    
    升级指导。
    
    **取值范围**：
    
    不涉及。
  risk.service_impact_duration
    string    **参数解释**：
    
    预估业务影响时长。
    
    **取值范围**：
    
    不涉及。
  risk.upgrade_duration
    string    **参数解释**：
    
    预估升级时长。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "can_upgrade": true,
  "current_version": "2.23.12.000",
  "latest_version": "2.24.03.000",
  "risk": {
    "guidance": "https://support.huaweicloud.com/usermanual-taurusdb/taurusdb_11_0044.html",
    "influence": "升级会重启实例，服务可能会出现1次30秒内的闪断，请您尽量在业务低峰期执行该操作，并确保您的应用有自动重连机制。",
    "level": 1,
    "service_impact_duration": "30秒内。",
    "suggest": "此内核版本存在性能问题，最新版本已经优化该问题，建议客户业务低峰期升级小版本到最新版本。如对上述风险或者版本信息有疑问，您可登录华为云官网提交工单进行咨询。",
    "upgrade_duration": "5-10分钟。"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
