# ShowSkillList

获取技能列表。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v1/skill-market/skills`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --charge_model
    optional    integer    query    收费模式，0表示永久免费，1表示收费，2表示30天试用，3表示365天试用，4表示收费（永久使用）
  --charge_models
    optional    string    query    收费模式多选，0表示永久免费，1表示收费，2表示30天试用，3表示365天试用，4表示收费（永久使用），分隔符为|，例如输入为1|2|3
  --chip
    optional    string    query    技能芯片类型，其值为Ascend 310,Ascend 310(Atlas 200 DK)，Arm，x86，3516CV500,3519AV100,3519V101,3516DV300,3516EV200,3516EV300,3518EV300
  --device_types
    optional    string    query    设备类型校验，允许输入多个设备类型，用|分隔，例如设备a|设备b。每种设备类型不允许#~^$%&*<>{}[]'|字符，长度1到100。最多50个设备类型
  --limit
    optional    integer    query    每页显示的条目数量, 最大 100，默认值 10
  --offset
    optional    integer    query    查询的起始位置, 默认值 0
  --permission
    optional    string    query    技能可见权限，支持公开可见public以及白名单whitelist
  --platform
    optional    string    query    技能操作系统平台，其值为：Linux，Android， iOS， LiteOS，Windows
  --scenes
    optional    string    query    技能适用场景，支持多选，分隔符|，例如场景a|场景b，每种场景不允许输入#~^$%&*<>{}\\[\\]'\\|等字符，长度100以内，最多20个设备类型。
  --skill_form
    optional    string    query    技能形式，no_termplate不支持Modelbox部署模板，support_template支持Modelbox模板。
  --skill_name
    optional    string    query    技能名称，支持模糊匹配。中英文、数字、下划线、中划线 长度[1-60]
  --status
    optional    integer    query    技能审核状态状态，1表示审核通过，2表示审核不通过，0表示待审核
  --template_source
    optional    string    query    技能来源，分别hilens，ma_pro，studio
  --type
    optional    string    query    技能类型，lite表示使用于海思芯片的轻量型技能。standard表示标准技能。
```

## 请求示例

1. 执行 `hcloud HiLens ShowSkillList/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ShowSkillList/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "charge_model": 1,
    "charge_models": "value",
    "chip": "value",
    "device_types": "value",
    "limit": 1,
    "offset": 1,
    "permission": "value",
    "platform": "value",
    "scenes": "value",
    "skill_form": "value",
    "skill_name": "value",
    "status": 1,
    "template_source": "value",
    "type": "value"
  }
}
```

```bash
hcloud HiLens ShowSkillList/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].sub_scenes
    string    技能应用场景
  data.[N].app_template_id
    string    应用模板ID
  data.[N].icon
    string    技能图标
  data.[N].version_num
    integer    技能版本数量
  data.[N].description
    string    技能描述
  data.[N].product_info.[N]
    array<string>    计费编码信息
  data.[N].type
    string    技能类别，分为standard和lite
  data.[N].platform
    string    技能操作系统平台，其值为：Linux，Android， iOS， LiteOS，Windows
  data.[N].self_dev_flag
    integer    自研标识，1表示是HiLens自研算法。
  data.[N].measure_type
    string    计费类型，physical_src表示物理量标，如按周期收费。 src表示一次性
  data.[N].approval_result
    string    技能审核结果
  data.[N].update_time
    string    更新时间，形如2022-06-30 17:22:48 GMT+08:00
  data.[N].channel_limit
    integer    通道数
  data.[N].publish_time
    string    发布时间
  data.[N].resource_step_size
    integer    步长
  data.[N].approval_time
    string    审批时间
  data.[N].cloud_service_type
    string    云服务编码
  data.[N].summary
    string    摘要
  data.[N].test_status
    integer    测试状态
  data.[N].chip
    string    芯片
  data.[N].is_verify_model
    boolean    是否校验模型
  data.[N].format
    string    技能类型，文件类型file，镜像类型iamge
  data.[N].resource_type
    string    资源类别
  data.[N].version
    string    技能版本
  data.[N].measure_unit
    string    计费单位 qps 表示按qps收费，road表示技能路数instance 表示按实例收费
  data.[N].tags.[N]
    array<string>    标签
  data.[N].size
    integer    技能大小
  data.[N].test_result
    string    测试结果
  data.[N].install_times
    integer    安装次数
  data.[N].privacy_policy.[N]
    array<string>    隐私条款
  data.[N].name
    string    技能名字
  data.[N].scenes.[N]
    array<string>    技能场景
  data.[N].charge_model
    integer    计费模式
  data.[N].resource_spec_code
    string    云服务资源编码
  data.[N].skill_id
    string    技能ID
  data.[N].developer
    string    开发者名字
  data.[N].main_scenes
    string    主场景
  data.[N].device_types.[N]
    array<string>    所支持的设备类别
  data.[N].status
    integer    技能状态
  total
    integer    总数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "app_template_id": null,
      "approval_result": "ok",
      "approval_time": "2022-06-30 17:22:48 GMT+08:00",
      "channel_limit": 16,
      "charge_model": 2,
      "chip": "Ascend 310",
      "cloud_service_type": null,
      "description": null,
      "developer": "EI_HiLens_1",
      "device_types": [],
      "format": "file",
      "icon": null,
      "install_times": 0,
      "is_verify_model": false,
      "main_scenes": "园区",
      "measure_type": "physical_src",
      "measure_unit": "qps",
      "name": "createmOXIL",
      "platform": "Linux",
      "privacy_policy": [],
      "product_info": [],
      "publish_time": "2022-06-30 17:24:07 GMT+08:00",
      "resource_spec_code": null,
      "resource_step_size": 1,
      "resource_type": null,
      "scenes": [],
      "self_dev_flag": 1,
      "size": 1439,
      "skill_id": "dc7751f1896d46eba688765d72615de0",
      "status": 1,
      "sub_scenes": "行人轨迹",
      "summary": null,
      "tags": [],
      "test_result": null,
      "test_status": 0,
      "type": "standard",
      "update_time": "2022-06-30 17:22:48 GMT+08:00",
      "version": "1.0.0",
      "version_num": 1
    }
  ],
  "total": 10500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
