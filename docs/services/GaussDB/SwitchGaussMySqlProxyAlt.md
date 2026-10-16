# SwitchGaussMySqlProxyAlt

更改数据库代理ALT开关。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/alt`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --proxy_id
    required    string    path    **参数解释**：
    
    数据库代理ID，此参数是数据库代理的唯一标识。
    
    获取方法请参见[查询数据库代理信息列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlProxyList.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为po01，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --alt_enabled
    required    string    body    **参数解释**：
    
    ALT开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - on：开启。
    
    - off：关闭。
    
    **默认取值**：
    
    不涉及。
  --alt_for_readonly
    optional    string    body    **参数解释**：
    
    只读ALT开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - on：开启。
    
    - off：关闭。
    
    **默认取值**：
    
    off。
```

## 请求示例

1. 执行 `hcloud GaussDB SwitchGaussMySqlProxyAlt --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SwitchGaussMySqlProxyAlt --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alt_enabled": "value",
    "alt_for_readonly": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB SwitchGaussMySqlProxyAlt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "a4217ac4-12cd-4fb3-acfc-db4a4a1896ea"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
