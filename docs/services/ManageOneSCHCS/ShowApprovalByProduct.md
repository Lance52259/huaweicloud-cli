# ShowApprovalByProduct

根据产品ID查询审批流程。
1. 查询产品关联的审批流程时，可以通过need_detail参数控制是否查询审批流程详情
接口请求示例如下：
rest/product/v3.0/{product_id}/approval?need_detail=true
接口响应如下：
{
    "total": 2,
    "approvalList": [
        {
            "action": "apply",
            "action_Name": "{\"zh_CN\":\"申请\",\"en_US\":\"Request\"}",
            "process_id": "审批流程id",
            "process_details": "{\"create_time\":\"2022-07-29 09:18:36\",\"level\":1,\"user_name\":\"bss_admin\",\"description\":\"aa\",\"process_step_users\":[{\"vdc_name\":\"operationadministrator\",\"process_step_id\":\"审批流程id\",\"step_users_name\":\"bss_admin\",\"step_id\":1,\"vdc_id\":\"0\"}],\"vdc_id\":\"0\",\"update_time\":\"2022-09-22 14:13:56\",\"user_id\":\"5836a76e6c15442da853726a2476763b\",\"name\":\"testLevel\",\"process_type\":\"system\",\"id\":\"d6037d92-0a24-4564-9a5b-63641e98accc\",\"status\":\"published\"}"
        },
        {
            "action": "clone",
            "action_Name": "{\"zh_CN\":\"克隆\",\"en_US\":\"Clone\"}",
            "process_id": "审批流程id",
            "process_details": "{\"create_time\":\"2022-07-29 09:18:36\",\"level\":1,\"user_name\":\"bss_admin\",\"description\":\"aa\",\"process_step_users\":[{\"vdc_name\":\"operationadministrator\",\"process_step_id\":\"b0890b10-e1d4-49ca-a058-4299257393e6\",\"step_users_name\":\"bss_admin\",\"step_id\":1,\"vdc_id\":\"0\"}],\"vdc_id\":\"0\",\"update_time\":\"2022-09-22 14:13:56\",\"user_id\":\"5836a76e6c15442da853726a2476763b\",\"name\":\"testLevel\",\"process_type\":\"system\",\"id\":\"d6037d92-0a24-4564-9a5b-63641e98accc\",\"status\":\"published\"}"
        }
    ],
    "version": null
}
如果need_detail=false，则接口响应中的process_details参数就返回null

2. 查询产品某个审批项关联的审批流程，通过action参数查询
接口请求示例如下：
rest/product/v3.0/{product_id}/approval?need_detail=true&action=apply
接口响应示例如下：
{
    "total": 1,
    "approvalList": [
        {
            "action": "apply",
            "action_Name": "{\"zh_CN\":\"申请\",\"en_US\":\"Request\"}",
            "process_id": "审批流程id",
            "process_details": "{\"create_time\":\"2022-07-29 09:18:36\",\"level\":1,\"user_name\":\"bss_admin\",\"description\":\"aa\",\"process_step_users\":[{\"vdc_name\":\"operationadministrator\",\"process_step_id\":\"b0890b10-e1d4-49ca-a058-4299257393e6\",\"step_users_name\":\"bss_admin\",\"step_id\":1,\"vdc_id\":\"0\"}],\"vdc_id\":\"0\",\"update_time\":\"2022-09-22 14:13:56\",\"user_id\":\"5836a76e6c15442da853726a2476763b\",\"name\":\"testLevel\",\"process_type\":\"system\",\"id\":\"d6037d92-0a24-4564-9a5b-63641e98accc\",\"status\":\"published\"}"
        }
    ],
    "version": null
}

3. 查询产品发布阶段或上线阶段关联的审批流程，通过history参数查询
接口请求示例如下：
rest/product/v3.0/{product_id}/approval?need_detail=true&history=online
接口响应示例如下：
{
    "total": 2,
    "approvalList": [
        {
            "action": "apply",
            "action_Name": "{\"zh_CN\":\"申请\",\"en_US\":\"Request\"}",
            "process_id": "审批流程id",
            "process_details": "{\"create_time\":\"2022-09-05 05:42:41\",\"level\":1,\"process_step_users\":[{\"process_step_id\":\"c856f0ab-5248-4d67-a690-a8a770db67af\",\"step_users_name\":\"bss_adm\",\"step_id\":1}],\"vdc_id\":\"-1\",\"third_system_id\":\"3\",\"update_time\":\"2022-09-05 05:42:41\",\"name\":\"test\",\"third_process_id\":\"05f3a2f1-053b-4b13-a68a-cf8090f7f4c5\",\"process_type\":\"external\",\"id\":\"05f3a2f1-053b-4b13-a68a-cf8090f7f4c5\",\"status\":\"published\"}"
        },
        {
            "action": "clone",
            "action_Name": "{\"zh_CN\":\"克隆\",\"en_US\":\"Clone\"}",
            "process_id": "审批流程id",
            "process_details": "{\"create_time\":\"2022-11-14 08:12:13\",\"level\":1,\"process_step_users\":[{\"process_step_id\":\"5895569a-e54a-4f53-8459-ac4d7ecd2e6f\",\"step_users_name\":\"test\",\"step_id\":1}],\"vdc_id\":\"-1\",\"third_system_id\":\"3\",\"update_time\":\"2022-11-14 08:12:13\",\"name\":\"test\",\"third_process_id\":\"fc2b0142-d527-47eb-b9e9-da8c6f709be1\",\"process_type\":\"external\",\"id\":\"fc2b0142-d527-47eb-b9e9-da8c6f709be1\",\"status\":\"published\"}"
        }
    ],
    "version": null
}


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/{{product_id}}/approval`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --product_id
    required    string    path    产品ID。
  --need_detail
    required    boolean    query    是否需要查询审批详情。
  --action
    optional    string    query    使用产品的动作类型。
  --history
    optional    string    query    查询发布、上线的历史审批记录。
  --huawei_cloud_domain_id
    optional    string    query    查询华为云租户关联的审批
  --huawei_cloud_vdc_id
    optional    string    query    查询华为云vdc关联的审批
  --limit
    optional    string    query    页数。范围1~999
  --region_id
    optional    string    query    查询区域id
  --service_type
    optional    string    query    服务分类。范围1~32
  --start
    optional    string    query    页码。范围0~9999
  --vdc_id
    optional    string    query    租户ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowApprovalByProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowApprovalByProduct --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "product_id": "value"
  },
  "query": {
    "action": "value",
    "history": "value",
    "huawei_cloud_domain_id": "value",
    "huawei_cloud_vdc_id": "value",
    "limit": "value",
    "need_detail": true,
    "region_id": "value",
    "service_type": "value",
    "start": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowApprovalByProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approvalList": [
    {
      "action": "apply",
      "actionName": "{\"zh_CN\":\"Applyfor\",\"en_US\":\"Applyfor\"}",
      "process_details": "jsonstring",
      "process_id": "string"
    }
  ],
  "total": "1"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
