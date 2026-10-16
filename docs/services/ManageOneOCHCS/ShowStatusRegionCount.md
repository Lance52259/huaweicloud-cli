# ShowStatusRegionCount

查询区域的虚拟机、物理机不同状态数目统计。查询范围：仅支持查询本级ManageOne容量数据。

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99.9%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1min|
  |吞吐量|1200 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/capacity/v1/capbase/regions/{{regionId}}/statistics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --regionId
    required    string    path    逻辑区域的ID，获取参考“资源管理”章节中“查询指定资源类型的所有实例”接口，接口url为“rest/cmdb/v1/instances/SYS_BusinessRegion”，具体值为响应示例中“objList” 中“resId”。范围是0 - FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF，16进制32位数，支持同时传入多个区域ID求容量总和，传入多个区域ID时使用逗号分隔。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowStatusRegionCount --cli-profile=profileName --regionId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host": {
    "fault": 0,
    "normal": 601,
    "other": 0,
    "poweroff": 0
  },
  "manager-vm": {
    "hibernated": 0,
    "other": 54,
    "running": 9987,
    "stopped": 3251
  },
  "vm": {
    "hibernated": 0,
    "other": 14,
    "running": 7550,
    "stopped": 1818
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
