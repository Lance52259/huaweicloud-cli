# ShowStatsConfigs

查询热点统计、CES上报配置。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/stats-configs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    统计配置数量
    **取值范围：**
    不涉及
  data.[N].config_type
    integer    **参数解释：**
    配置类型
    **取值范围：**
    - 0：热点统计
    - 1：ces上报
  data.[N].resource_type
    string    **参数解释：**
    资源类型
    **取值范围：**
    - domain：域名，对应resource_name需配置为域名
    - account：账号，对应resource_name需配置为账号
  data.[N].resource_name
    string    **参数解释：**
    资源名称
    > 账号或域名
    
    **约束限制：**
    不涉及
    **取值范围：**
    多个域名以英文逗号分隔
  data.[N].config_info.url.enable
    boolean    **参数解释：**
    配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - true：打开
    - false：关闭
    
    **默认取值：**
    不涉及
  data.[N].config_info.url.limit
    integer    **参数解释：**
    热点统计配置指标的上报数量
    > 如top_url 100、top_url 1000
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-2000
    **默认取值：**
    不涉及
  data.[N].config_info.url.sort_by_code
    boolean    **参数解释：**
    热点统计类指标是否支持按状态码上报
    **约束限制：**
    不涉及
    **取值范围：**
    - true：热点统计类指标支持按状态码上报
    - false：热点统计类指标不支持按状态码上报
    
    **默认取值：**
    不涉及
  data.[N].config_info.ua.enable
    boolean    **参数解释：**
    配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - true：打开
    - false：关闭
    
    **默认取值：**
    不涉及
```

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
