# ImportOtherResource

管理线下设备提供IDC离线资源纳管功能-导入IDC离线资源。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/other-resources/import`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --file
    required    file    formData    **参数解释：**
    上传的物理机/虚拟机/中间件设备下载模板excel（相关的设备信息）。
    **约束限制：**
    不涉及。
    **取值范围：**
    物理机/虚拟机/中间件设备下载模板excel（相关的设备信息）。
    **默认取值：**
    不涉及。
  --region_id
    required    string    formData    **参数解释：**
    区域id。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度在[0,64]之间。
    **默认取值：**
    不涉及。
  --type
    required    string    formData    **参数解释：**
    导入类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - vm：虚拟机。
    - PM：物理机。
    - Middleware：中间件设备。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC ImportOtherResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ImportOtherResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file",
    "region_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ImportOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    integer    **参数解释：**
    成功数即excel表中数据通过校验成功的数据条数。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总条数即excel表中数据的总数据条数。
    **取值范围：**
    不涉及。
  error_list.[N]
    array<string>    **参数解释：**
    失败信息集合即excel表格中校验失败报错信息组合。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "value": {
    "data": {
      "errorList": [],
      "success": 25,
      "total": 25
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
