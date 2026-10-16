# BatchChangeInstanceSpecification

批量变更数据库实例的规格。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/batch/flavor`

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
    
    **默认取值**：
    
    en-us。
  --instance_ids.[N]
    required    array<string>    body    **参数解释**：
    
    批量规格变更的实例ID列表。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    实例ID只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --spec_code
    required    string    body    **参数解释**：
    
    规格码。
    
    获取方法请参见[查询数据库规格](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlFlavors.html)中的响应参数"spec_code"。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --is_auto_pay
    optional    string    body    **参数解释**：
    
    批量变更包年/包月实例规格时可指定，表示是否自动从客户的账户中支付。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - true：自动支付，默认该方式。
    - false：手动支付。
    
    **默认取值**：
    
    true。
```

## 请求示例

1. 执行 `hcloud GaussDB BatchChangeInstanceSpecification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB BatchChangeInstanceSpecification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "is_auto_pay": "value",
    "spec_code": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB BatchChangeInstanceSpecification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_ids.[N]
    array<string>    **参数解释**：
    
    批量规格变更的任务ID列表，仅变更按需实例时会返回该参数。
    
    **取值范围**：
    
    不涉及。
  order_ids.[N]
    array<string>    **参数解释**：
    
    批量规格变更订单ID列表，仅变更包年/包月实例时会返回该参数。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
