# BatchCreatePublicZonesTask

提交批量创建公网域名任务，返回任务ID。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/operation-task/batch-create-zone`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_names.[N]
    required    array<string>    body    **参数解释：**
    域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    由多个以点分隔的字符串组成，可包含字母、数字、汉字、中划线，中划线不能在开头或末尾，单个字符串不超过63个字符，域名总长度不超过254个字符。
    **默认取值：**
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释：**
    域名所属的企业项目ID。可以使用该字段过滤企业项目下的域名。
    **约束限制：**
    不涉及。
    **取值范围：**
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DNS BatchCreatePublicZonesTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS BatchCreatePublicZonesTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "zone_names": [
      {}
    ]
  }
}
```

```bash
hcloud DNS BatchCreatePublicZonesTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    **参数解释：**
    批量操作任务的ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "97a820bba45f04abba75f9f82525fb11"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
