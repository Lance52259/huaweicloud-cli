# ShowStatsConfigs

查询热点统计、CES上报配置。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/stats-configs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --config_type
    required    integer    query    **参数解释：**
    配置类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0：热点统计
    - 1：ces上报
    **默认取值：**
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    分页查询每页的数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    查询偏移量
    > 表示跳过多少个数据开始查询
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-65535
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud CDN ShowStatsConfigs/v2 --cli-profile=profileName --config_type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "config_info": {
        "ua": {
          "enable": true
        },
        "url": {
          "enable": true,
          "limit": 1000,
          "sort_by_code": true
        }
      },
      "config_type": 0,
      "resource_name": "all",
      "resource_type": "domain"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
