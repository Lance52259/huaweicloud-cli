# CreateGroup

创建VDC用户组。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.2/vdcs/{vdc_id}/groups"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vdc/v3.2/vdcs/{{vdc_id}}/groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --group.name
    required    string    body    用户组名称，不能以数字开头。只能由英文字母（不区分大小写），中文，数字，中划线，下划线组成，且不能命名为admin、power_user、或guest。长度范围是1到64位。
  --group.bind_vdc_user
    optional    boolean    body    是否绑定 vdc_user 角色，枚举值：true和false，默认为true。为false时，表示不绑定 vdc_user 角色。
  --group.description
    optional    string    body    说明，不能包含<或者>字符。长度：0到255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group": {
      "bind_vdc_user": true,
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "create_at": 0,
    "description": null,
    "display_name": "fdfdgfdf",
    "domain_id": null,
    "domain_name": null,
    "id": "2dd96cc1300740d68e23dfbb28d8be9a",
    "is_inherited": false,
    "name": "fdfdgfdf",
    "tag": null,
    "type": null,
    "vdc_id": null,
    "vdc_level": 0,
    "vdc_name": null
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
