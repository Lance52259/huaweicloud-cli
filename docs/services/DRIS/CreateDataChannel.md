# CreateDataChannel

创建业务通道，用于创建Edge消息上报的数据通道。

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/v2x-edges/{{v2x_edge_id}}/data-channel`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。
  --v2x_edge_id
    required    string    path    **参数说明**：Edge ID，用于唯一标识一个Edge。
  --platform_type
    required    string    body    **参数说明**：平台类型。
    
    **取值范围**：
    - DRIS：华为路网数字化平台
    - LITONG：利通
    - ZHONGQIYAN：中汽研
  --platform_para.address
    optional    string    body    **参数说明**：第三方业务平台的ip地址和端口。
  --platform_para.passwd
    optional    string    body    **参数说明**：鉴权密码，ITS800或者ATLAS500的密码
  --platform_para.username
    optional    string    body    **参数说明**：鉴权用户名。
```

## 请求示例

1. 执行 `hcloud DRIS CreateDataChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS CreateDataChannel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "platform_para": {
      "address": "value",
      "passwd": "value",
      "username": "value"
    },
    "platform_type": "value"
  },
  "path": {
    "project_id": "value",
    "v2x_edge_id": "value"
  }
}
```

```bash
hcloud DRIS CreateDataChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  platform_type
    string    **参数说明**：平台类型。
    
     **取值范围**：
     - DRIS：华为路网数字化平台
     - LITONG：利通
     - ZHONGQIYAN：中汽研
  platform_para.address
    string    **参数说明**：第三方业务平台的ip地址和端口。
  platform_para.username
    string    **参数说明**：鉴权用户名。
  platform_para.passwd
    string    **参数说明**：鉴权密码，ITS800或者ATLAS500的密码
  channel_status
    string    **参数说明**：华为路网数字化平台或第三方业务平台连接状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - INITIAL：初始化
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channel_status": "ONLINE",
  "platform_para": {
    "address": "127.0.0.1:8080",
    "passwd": "password",
    "username": "username"
  },
  "platform_type": "DRIS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
