# CreateConfigurationTemplate

创建参数模板。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --datastore.engine_version
    required    string    body    数据库版本。支持2.3版本，取值为“2.3”。
  --datastore.instance_mode
    required    string    body    部署形态。
  --name
    required    string    body    参数模板名称，不可与已有参数模板名称重复。
    取值范围：长度1到64位之间，区分大小写字母，可包含字母、数字、中划线、下划线或句点，不能包含其他特殊字符。
  --description
    optional    string    body    参数模板描述，默认为空。
    取值范围：长度不超过256，不能包含回车<>!&等特殊字符。
  --parameter_values.{*}
    optional    string    body    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义参数值。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss CreateConfigurationTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateConfigurationTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore": {
      "engine_version": "value",
      "instance_mode": "value"
    },
    "description": "value",
    "name": "value",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CreateConfigurationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数模板ID。
  name
    string    参数模板名称。
  created_at
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2022-08-09T03:06:52+0800",
  "id": "137eeaf0cc884ca4adffa9ebd101c115pr14",
  "name": "paramTemplate-del"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
