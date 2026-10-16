# SetStatsConfig

设置统计配置

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1/cdn/statistics/stats-configs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_name
    required    string    body    **参数解释：**
    资源名称
    > 账号或域名
    
    **约束限制：**
    不涉及
    **取值范围：**
    多个资源名称以英文逗号分隔
    **默认取值：**
    不涉及
  --resource_type
    required    string    body    **参数解释：**
    资源类型
    **约束限制：**
    不涉及
    **取值范围：**
    - domain：域名，对应resource_name需配置为域名
    - account：账号，对应resource_name需配置为账号
    **默认取值：**
    不涉及
  --config_info.ua.enable
    optional    boolean    body    **参数解释：**
    配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - true：打开
    - false：关闭
    **默认取值：**
    不涉及
  --config_info.url.enable
    optional    boolean    body    **参数解释：**
    配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - true：打开
    - false：关闭
    **默认取值：**
    不涉及
  --config_type
    optional    integer    body    **参数解释：**
    配置类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0：热点统计
    - 1：ces上报
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CDN SetStatsConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN SetStatsConfig/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config_info": {
      "ua": {
        "enable": true
      },
      "url": {
        "enable": true
      }
    },
    "config_type": 1,
    "resource_name": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CDN SetStatsConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
