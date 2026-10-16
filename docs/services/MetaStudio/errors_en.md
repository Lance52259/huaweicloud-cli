# MetaStudio (MetaStudio) Error Codes

This file is the model error code table for all operations of the service MetaStudio. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| MSS.20010113 | 200 | The photo contains sensitive content. | Check the photo. |
| MSS.20010114 | 200 | The task file contains sensitive content. | Check the file. |
| MSS.20010138 | 200 | The heartbeat of the livestream timed out. | Contact technical support. |
| MSS.20010146 | 200 | The heartbeat of the intelligent interaction task failed. | Contact technical support. |
| MSS.20010157 | 200 | The material was blocked because it contains sensitive information. Select another material. | Check the material file. |
| MSS.47000000 | 200 | Succeeded. | Succeeded. |
| MSS.50000001 | 200 | Undefined internal error. | Contact technical support. |
| MSS.50000002 | 200 | TTS task request failed. | Contact technical support. |
| MSS.50001001 | 200 | No front face identified in the input photo. | Upload a photo that contains a front face. |
| MSS.50001002 | 200 | Invalid WAV file uploaded for audio control. | Upload a valid WAV audio file. |
| MSS.50001003 | 200 | The input photo content is abnormal after Base 64 decoding | Please upload photos that can be decoded using Base 64 |
| MSS.50001004 | 200 | The WAV audio file uploaded for audio control is too short. | Upload a longer audio file. |
| MSS.50001005 | 200 | Unsupported photo file format. | Upload a photo file in a valid format. |
| MSS.50001006 | 200 | Improper proportion of the face in the input photo. | Upload a photo in which the proportion of the face ranges from 2% to 70%. |
| MSS.50001007 | 200 | Video upload failed after the video was created. | Contact technical support. |
| MSS.50001008 | 200 | Thumbnail upload failed after the video was created. | Contact technical support. |
| MSS.50001009 | 200 | Obtain the upload URL failed after the video was created. | Contact technical support. |
| MSS.50001010 | 200 | Obtain the input photo failed. | Contact technical support. |
| MSS.50001011 | 200 | Obtain the input audio failed. | Contact technical support. |
| MSS.50001012 | 200 | Unsupported input text length. | Upload text of fewer than 1,800 characters. |
| MSS.50001013 | 200 | Unsupported input audio size. | Upload an audio file smaller than 11 MB. |
| MSS.50001014 | 200 | Unsupported input image size. | Upload an image smaller than 48 MB. |
| MSS.50001015 | 200 | More than one face identified. Currently, only a photo with one face in it can be used to control the virtual avatar. | Upload an image with one face in it. |
| MSS.50001016 | 200 | Unsupported face rotation angle in the input photo. | Upload a photo that contains a front face. |
| MSS.50001017 | 200 | The face in the input photo is incomplete or not a natural one. | Upload a photo with a complete natural face in it. |
| MSS.50001018 | 200 | Unsupported mouth opening degree in the input photo. Currently, only a photo with a person's mouth closed in it can be used to control the virtual avatar. | Upload a photo with a person's mouth closed. |
| MSS.00020004 | 400 | Empty project ID in the tenant account token. | Check whether the account token was obtained properly. |
| MSS.00020005 | 400 | Tenant information not found. | Users need to access the virtual avatar service page or interface once. |
| MSS.00020012 | 400 | The quota allocated to the user exceeds the total quota. | Reduce the quota allocated. |
| MSS.00025001 | 400 | Incorrect resource allocation by the SP. | 1. Check whether the parameters called for the SP to allocate resources are abnormal.
2. Check whether the allocatable quota of the SP exceeds their maximum allocatable quota. |
| MSS.00025002 | 400 | Quantity of resources activated by the SP exceeds the resource quantity. | Reduce the quantity of resources to activate. |
| MSS.00025003 | 400 | Resource activated by the SP has expired. The current time is later than the resource expiration time. | Check whether the resource has expired. If yes, activate other normal resources. |
| MSS.00025004 | 400 | The quantity of pay-per-use resources allocated by the SP exceeds their maximum allocable quota. | Check the remaining resources in the pay-per-use resource package. Allocate other resources or make purchases. |
| MSS.00025006 | 400 | The quantity of allocated or reclaimed resources exceeds the maximum allocatable or reclaimable quota. | Reduce the number of resources to allocate or reclaim. |
| MSS.00025008 | 400 | The current customer has been associated with another SP. | Contact the customer to check whether the customer has been associated with another SP. If yes, contact the SP to disassociate the customer and try again. |
| MSS.10000001 | 400 | System error. Contact technical support. | Contact technical support. |
| MSS.10000002 | 400 | Request JSON error. | Check the request body JSON. |
| MSS.10000003 | 400 | The parameter violated the verification constraint. | Check the validity of the input parameter. |
| MSS.10001002 | 400 | Invalid URL parameter. | Check the URL validity. |
| MSS.10001006 | 400 | Asset creation task failed. | Create a new asset creation task. |
| MSS.10001007 | 400 | Asset file size cannot exceed 5,242,880 bytes. | Compress the file or replace it with a smaller one. |
| MSS.10001008 | 400 | The main asset file already exists. | Do not upload the main file repeatedly. |
| MSS.10001009 | 400 | The asset thumbnail file already exists. | Do not upload the thumbnail file repeatedly. |
| MSS.10001010 | 400 | Asset unavailable. | Use an asset in the ACTIVED status. |
| MSS.10001012 | 400 | The asset file already exists. | Do not upload the file repeatedly. |
| MSS.10001013 | 400 | Invalid asset status change. | Only assets in the ACTIVED or UNACTIVED status can be updated. |
| MSS.10001014 | 400 | Incorrect asset status update. | Asset status can only be changed to ACTIVED or UNACTIVED. |
| MSS.10001016 | 400 | The file does not exist in OBS. | Upload the file to OBS. |
| MSS.10001017 | 400 | Obtain token failed. | Contact technical support. |
| MSS.10001018 | 400 | File upload failed. | Contact technical support. |
| MSS.10001019 | 400 | Image rejected. | Use a compliant image. |
| MSS.10001020 | 400 | Abnormal SFS cache file processing. | Contact technical support. |
| MSS.10001022 | 400 | Obtain lock failed. | Contact technical support. |
| MSS.10001024 | 400 | Total file size too large. | Purchase an asset package. |
| MSS.10001025 | 400 | The {0} file does not exist. | Use a supported file format. |
| MSS.10001026 | 400 | The {0} file already exists. | Use a supported file format. |
| MSS.10001027 | 400 | {0} files: more than {1}. | Use a supported file format. |
| MSS.10001028 | 400 | The file type does not match {0}. | Use a supported file format. |
| MSS.10001030 | 400 | The transfer task does not exist. | Query correct transfer tasks. |
| MSS.10001031 | 400 | The asset transfer task timed out. | Use a correct transfer task. |
| MSS.10001033 | 400 | Too many files are being created. | Among files that are being created, confirm them or delete unnecessary ones. |
| MSS.10001034 | 400 | Invalid file format. | Use a supported file format. |
| MSS.10001035 | 400 | The text contains sensitive content. | Use compliant text. |
| MSS.10001036 | 400 | The product material list does not contain related thumbnail assets. | Use an image in the material list as the product's thumbnail. |
| MSS.10001037 | 400 | The product material list contains unavailable assets. | Do not use an abnormal asset as a material. |
| MSS.10001038 | 400 | The product material list contains unmatched assets. | Do not use assets whose types do not match the material requirements as materials. |
| MSS.10001039 | 400 | The product material list contains duplicate asset. | Do not use duplicate asset as a material. |
| MSS.10001040 | 400 | The associated asset added to the product material list is unavailable. | Use activated assets as product materials. |
| MSS.10001041 | 400 | Product not found. | Check the product data or add a product. |
| MSS.10001042 | 400 | Too many product materials. | Do not exceed the upper limit of materials. |
| MSS.10001043 | 400 | Invalid SFS service type. | Use a valid cache service type. |
| MSS.10001044 | 400 | Copy asset file failed. | Contact technical support. |
| MSS.10001045 | 400 | The name of the asset file to be copied is too long. | Shorten the name of the asset file to be copied. |
| MSS.10001046 | 400 | Invalid authorization token. | Check the token validity. |
| MSS.10001047 | 400 | Authorization token has expired. | Check the token validity. |
| MSS.10001048 | 400 | {0} files are not supported. | Use a supported file format. |
| MSS.20010005 | 400 | Duplicate script name. | Do not use duplicate script name. |
| MSS.20010008 | 400 | Duplicate asset name. | Do not use duplicate asset name. |
| MSS.20010016 | 400 | The assets in the script contain multiple rendering engines. | Check the asset engine attribute to ensure that the assets in a script use the same engine. |
| MSS.20010025 | 400 | Request DHIS failed (for virtual avatar meetings). | Contact technical support. |
| MSS.20010031 | 400 | Duplicate live room name. | Change the room name. |
| MSS.20010045 | 400 | Room information not found. | Check whether the entered room information is correct. |
| MSS.20010066 | 400 | Complete tasks cannot be modified. | Complete tasks cannot be modified. |
| MSS.20010067 | 400 | Audio file not found. | Check audio_config. |
| MSS.20010070 | 400 | Field verification error. | Check whether the parameter * is correctly configured. |
| MSS.20010073 | 400 | script_id cannot be empty for audio control. | script_id cannot be empty for audio control. |
| MSS.20010074 | 400 | The intelligent interaction task is not found or has expired. | Check whether the task exists or has expired. |
| MSS.20010083 | 400 | Interaction rule library not found. | Check whether the rule library parameters are correctly configured. |
| MSS.20010084 | 400 | Duplicate interaction rule library name. | Change the rule library name and try again. |
| MSS.20010087 | 400 | No event callback configuration. | Check whether event callback has been configured. |
| MSS.20010093 | 400 | Invalid URL. | Check whether the URL is correct. |
| MSS.20010101 | 400 | Download external assets repeatedly failed. | Check whether the URL is correct. |
| MSS.20010103 | 400 | Total size of video files too large (* > upper limit *). | Change the number or size of video files. |
| MSS.20010104 | 400 | Total size of image files too large (* > upper limit *). | Change the number or size of image files. |
| MSS.20010105 | 400 | Total size of audio files too large (* > upper limit *). | Change the number or size of audio files. |
| MSS.20010106 | 400 | Too many video files in the script *** (* > upper limit *). | Change the number of videos in the script *. |
| MSS.20010107 | 400 | Too many video files in the interaction rule * (* > upper limit *). | Change the number of videos in the rule *. |
| MSS.20010108 | 400 | Too many text characters (* > upper limit) in the paragraphs of this live room. | Shorten the script of this live room. |
| MSS.20010109 | 400 | Too many text characters in the paragraphs of the script * (* paragraphs > upper limit *). | Reduce the number of text characters of the script *. |
| MSS.20010110 | 400 | Invalid parameter in interaction rule *. {error message} | Modify the incorrect parameter * in the rule *. |
| MSS.20010119 | 400 | Resource * has been used and cannot be deleted. | Contact technical support. |
| MSS.20010120 | 400 | The photo size exceeds 16 MB. | Use a photo smaller than 16 MB. |
| MSS.20010131 | 400 | Timbre ID unavailable. Check the timbre ID. | Check the timbre asset ID. |
| MSS.20010136 | 400 | Uploaded file too large. | Check the file size. |
| MSS.20010140 | 400 | Invalid asset ID. | Check the parameter. |
| MSS.20010142 | 400 | Insufficient quota for photo-based virtual avatar video production. | Purchase more quota. |
| MSS.20010143 | 400 | When the background is an image, background_config cannot be set to null. | Check the parameter. |
| MSS.20010144 | 400 | Insufficient 4K resources for 2D videos. | Purchase more quota. |
| MSS.20010145 | 400 | Image resolution exceeds 4K. | Check the image resolution. |
| MSS.20010147 | 400 | Command delivery failed. | Contact technical support. |
| MSS.20010148 | 400 | Duplicate interaction room name. | Change the room name. |
| MSS.20010151 | 400 | Invalid parameter. Error details: {0} | Check the parameter. |
| MSS.20010152 | 400 | Invalid parameter during room creation. | Check the parameter. |
| MSS.20010153 | 400 | No timbre available and text cannot be inserted. | Check the live room configuration. |
| MSS.20010155 | 400 | Use a correct {ASSET_TYPE} asset. | Check the asset type. |
| MSS.20010156 | 400 | Too many characters in the script. | Too many characters in the script. |
| MSS.20010211 | 400 | insufficient resource chat ncj concurrent quota, room {0} running reuse resource jobs |  |
| MSS.20020001 | 400 | Check the task status. | Check whether the task status is correct. |
| MSS.20020002 | 400 | The task has been deleted or does not exist. | Check whether the task information is correct. |
| MSS.20020004 | 400 | The training data is incorrect. Check and submit the data again. | Check whether the training data meets the requirements. |
| MSS.20020005 | 400 | Training failed. | Contact technical support. |
| MSS.20020007 | 400 | Invalid file format. | Upload a valid file. |
| MSS.20020008 | 400 | Too many ongoing tasks. Try again later. | Too many ongoing tasks. Try again later. |
| MSS.20020010 | 400 | Invalid authorization letter. Check and upload it again. | Invalid authorization letter. Check and upload it again. |
| MSS.20020011 | 400 | Invalid uploaded audio file format. Use a valid format and upload as instructed. | Invalid uploaded audio file format. Use a valid format and upload as instructed. |
| MSS.20020012 | 400 | Invalid file format in the package. | Invalid file format in the package. Submit a package with supported file formats. |
| MSS.20020013 | 400 | Upload a valid ZIP package. | Upload a valid ZIP package. |
| MSS.20020014 | 400 | Insufficient quota. | Purchase more quota. |
| MSS.20020015 | 400 | The uploaded text is not in the selected language. Upload text in the selected language. | Check whether the text and voice are consistent and upload the text again. |
| MSS.20020016 | 400 | The number of WAV and TXT files in the package does not meet the requirements. | Upload the script again as instructed. |
| MSS.20020017 | 400 | The number of WAV files in the package does not meet the requirements. | Upload the script again as instructed. |
| MSS.20020018 | 400 | The uploaded audio cannot be parsed into a WAV file. Upload the audio in a supported format. | Check the audio format and upload the audio in a supported format. |
| MSS.20020022 | 400 | Too many files in the package. Remove unnecessary files and upload the package again. | Remove unnecessary files and upload the package again. |
| MSS.20020023 | 400 | Compressed package too large. Check the files in it and upload the package again. | Ensure that the package content is correct and upload the package again. |
| MSS.20020024 | 400 | Compressed package too large. | Check the files in the compressed package and upload the package again. |
| MSS.20020025 | 400 | The compressed package can contain only one directory, and all training data must be stored in the same directory. Check the package and upload it again. | Remove unnecessary directories and upload the package again. |
| MSS.20020026 | 400 | Do not use special characters such as \/:*<>\\| to name files in the compressed package. | Correct the file name and upload the package again. |
| MSS.20020027 | 400 | The training data does not exist. | Upload training data. |
| MSS.20020028 | 400 | The uploaded audio does not match the text. Check and upload the audio again. | Upload an audio that matches the text. |
| MSS.20020029 | 400 | Unsupported audio file duration. | Upload an audio file of the required duration. |
| MSS.20020030 | 400 | The pre-uploaded file is not found in the OBS bucket. | Upload a file first. |
| MSS.20020031 | 400 | The uploaded file is not the same as the pre-uploaded one. | Upload a valid file. |
| MSS.20020032 | 400 | Generate a preview audio file failed. | Generate a preview audio file again. |
| MSS.20020033 | 400 | No sample audio found in the asset. | Please contact the administrator. |
| MSS.20020034 | 400 | Audio trimming based on the labeling information failed. | Please contact the administrator. |
| MSS.20020035 | 400 | Audio trimming using JSS failed. | Please contact the administrator. |
| MSS.20020036 | 400 | No labeled file uploaded by JSS. | Please contact the administrator. |
| MSS.20020040 | 400 | The number of audio files in the uploaded attachment is different from that of text files. | Check whether the number of TXT files is the same as that of WAV files in the uploaded attachment. |
| MSS.20020043 | 400 | Select at least one style tag. | Select an audio file as the default one. |
| MSS.20050004 | 400 | Obtain asset information failed. | Contact technical support. |
| MSS.20050005 | 400 | Obtain asset information failed due to invalid asset ID or project ID. | Check the asset ID or project ID. |
| MSS.20050013 | 400 | Obtain task information failed due to invalid task ID or project ID. | Check the task ID and project ID. |
| MSS.20050015 | 400 | WebSocket request failed. | Check whether the WebSocket message sent is empty. |
| MSS.20050029 | 400 | AK/SK not configured for DupDub. | Configure an AK/SK for DupDub. |
| MSS.20050035 | 400 | Invalid AK/SK for DupDub. | Change the AK/SK. |
| MSS.41000001 | 400 | The task cannot be executed due to incorrect task status. | Check the task status. |
| MSS.41000002 | 400 | Check whether the task name contains special characters. | Check whether the task name contains special characters. |
| MSS.41000004 | 400 | Too many training tasks. | Delete old tasks. |
| MSS.41000014 | 400 | OBS segmentation failed. | Resubmit the task or contact technical support. |
| MSS.41000018 | 400 | The task cannot be found or cannot be deleted. | Check whether the task exists and whether the task is running. |
| MSS.45000001 | 400 | Asset file missing. | Check whether the role model is valid in the user request parameters. |
| MSS.45000002 | 400 | Error environment. | This error is not triggered currently. Ignore it. |
| MSS.45000003 | 400 | Unsupported uploaded video. | Check whether the user video is complete and whether there are error frames. |
| MSS.45000004 | 400 | Unsupported asset type. | Determine the specific unsupported uploaded file based on the description. |
| MSS.45000005 | 400 | Unsupported uploaded background image. | Check whether the background image is supported. |
| MSS.45000006 | 400 | Process initialization failed. | This error is not triggered currently. Ignore it. |
| MSS.45000007 | 400 | Invalid download URL. | Check whether the download URL is valid based on the error description. |
| MSS.45000008 | 400 | Unsupported audio. | This error is not triggered currently. Ignore it. |
| MSS.45000009 | 400 | Invalid RTMP URL. | Check the RTMP URL. |
| MSS.45000010 | 400 | RTMP stream push interrupted. | Check whether the RTMP URL is normal. |
| MSS.45000011 | 400 | The uploaded video cannot be larger than 1 GB. | Upload a smaller video file. |
| MSS.45000012 | 400 | Too many foreground images uploaded. Upload up to 100 images. | Upload fewer images. |
| MSS.45000013 | 400 | Unsupported image format. | Change the image format to a supported one. |
| MSS.45000014 | 400 | Some uploaded foreground images cannot be parsed. | Replace the images that cannot be parsed. |
| MSS.45000015 | 400 | Unsupported format of the task content delivered by the MPS service. | Contact technical support. |
| MSS.45000016 | 400 | Incorrect text in the user's script. | Rectify the fault following the error message. |
| MSS.45000017 | 400 | Read the ONNX file failed. | Contact technical support. |
| MSS.45000018 | 400 | Incorrect frame sequence number of the model file. | This error is not triggered currently. Ignore it. |
| MSS.45000019 | 400 | Decompress the model file failed. | Contact technical support. |
| MSS.45000020 | 400 | The resolution of the uploaded image exceeds 4K, which is not supported. | Upload an image of lower resolution. |
| MSS.45000021 | 400 | Initialize the inference module failed. | Contact technical support. |
| MSS.45000022 | 400 | The landscape model and the portrait model cannot be used together. | Use models of the same type. |
| MSS.45000023 | 400 | Operations such as closing the page will cause exit from the RTC room. After the timeout interval expires, the worker automatically ends the task. | Ask the user not to close the page for a long time. |
| MSS.47010001 | 400 | Dialog does not exist. |  Check whether the operation is correct or contact technical support.  |
| MSS.47010011 | 400 | Task ID already exists. | Try again later or contact technical support to locate and rectify the fault. |
| MSS.47010019 | 400 | Too many skills. | Contact technical support to increase the maximum quantity. |
| MSS.47010020 | 400 | Skill name already exists. | Use a new skill name. |
| MSS.47010021 | 400 | Skill ID already exists. | Use a new skill ID. |
| MSS.47010022 | 400 | Skill not found. | Use a correct skill ID. |
| MSS.47010024 | 400 | Q&A pair topic already exists. | Configure another topic. |
| MSS.47010026 | 400 | Too many Q&A pairs. | Contact technical support to increase the maximum quantity. |
| MSS.47010027 | 400 | Q&A pair not found. | Use a correct question ID. |
| MSS.47010029 | 400 | Question already exists. | Set a new question. |
| MSS.47010030 | 400 | Question not found. | Use a correct question ID. |
| MSS.47010032 | 400 | Empty question list. | Enter a correct question list. |
| MSS.47010033 | 400 | Application name already exists. | Use a new application name. |
| MSS.47010034 | 400 | Application does not exist | Check whether the operation is correct or contact technical support.  |
| MSS.47010041 | 400 | Activation code not found. | Use a correct activation code ID or configure a new activation code. |
| MSS.47010049 | 400 | Slider verification code not found. | Please try again.  |
| MSS.47010050 | 400 | Slider verification failed. | Please try again. |
| MSS.47010051 | 400 | Too many failures of slider verification. | Try again later. |
| MSS.47010052 | 400 | Activation code already exists. | Only one activation code can be configured for each robot. |
| MSS.47010054 | 400 | The agency is not found and cannot be removed. | Contact technical support. |
| MSS.47010059 | 400 | The room ID already associate with another robot | Check whether the operation is correct or contact technical support.  |
| MSS.47010060 | 400 | Greeting not found. | Use a correct greeting ID. |
| MSS.47010062 | 400 | Greeting already exists. | Only one greeting can be configured for each robot. |
| MSS.47010064 | 400 | Too many alternative questions. | Contact technical support to increase the maximum quantity. |
| MSS.47010065 | 400 | Dialog task ends abnormally. | Refresh the page. |
| MSS.47010066 | 400 | Frequently asked question does not exist. | No action is required. |
| MSS.47010068 | 400 | Too many frequently asked questions. Contact the development team. | Contact technical support. |
| MSS.47010069 | 400 | Frequently asked question already exists. | Set another frequently asked question. |
| MSS.47010071 | 400 | The configuration failed the review due to sensitive information in the input content. | Modify the configuration and delete sensitive information. |
| MSS.47010072 | 400 | Empty Q&A pair list. | Use correct Q&A pair information. |
| MSS.47010073 | 400 | Too many Q&A pairs in the list. | Reduce the number of Q&A pairs in the list. |
| MSS.47010074 | 400 | Import the Q&A pair failed. | Modify the import configuration according to the failure cause. |
| MSS.47010075 | 400 | Empty Q&A pair ID. | Use a correct Q&A pair ID. |
| MSS.47010076 | 400 | Empty parameter sisHotWords. | Use a correct sisHotWords. |
| MSS.47010077 | 400 | Keyword record already exists. | Only one keyword record can be created for the same region or language. |
| MSS.47010078 | 400 | The queried keyword record is not found or does not allow for access. | Check the keyword record and permission. |
| MSS.47010080 | 400 | The request parameter does not contain vocabularyId. | Use a correct vocabularyId. |
| MSS.47010081 | 400 | The request parameter does not contain sisProjectId. | Use a correct sisProjectId. |
| MSS.47010082 | 400 | The request parameter does not contain language. | Use a correct language. |
| MSS.47010090 | 400 | Empty app ID. | Use a correct app ID. |
| MSS.47010091 | 400 | Empty App Key. | Use a correct App Key. |
| MSS.47010092 | 400 | Empty App Secret. | Use a correct App Secret. |
| MSS.47010093 | 400 | Invalid App Type. | Use a correct App Type. |
| MSS.47010094 | 400 | Empty DupDub configuration. | Use a correct DupDub configuration. |
| MSS.47010095 | 400 | Invalid Region. | Use a correct Region. |
| MSS.47010096 | 400 | Invalid CBS agency. | Check whether the CBS agency is normal. |
| MSS.47010097 | 400 | Invalid CBS project ID. | Use a correct CBS project ID. |
| MSS.47010098 | 400 | Application creation failed due to the empty role ID. | Use a correct role ID. |
| MSS.47010102 | 400 | Empty robot ID. | Use a correct robot ID. |
| MSS.47010103 | 400 | Dialog request failed due to an unsupported operation. | Check whether the operation is correct or contact technical support.  |
| MSS.47010106 | 400 | Establish session failed because parameters are invalid. | Check whether the operation is correct or contact technical support.  |
| MSS.47010109 | 400 | Start the dialog failed because the dialog is not in the waitConnect status. | This is an internal error and does not affect the service. No action is required. |
| MSS.47010110 | 400 | CBS application verified but there is no agency. | No agency for the CBS application. Create an agency to ensure good functionality. |
| MSS.47010114 | 400 | Third-party text control failed because the text length exceeds the maximum. | Ensure supported text length for third-party text control. |
| MSS.47010115 | 400 | Third-party text control failed because the value of the parameter seq is lower than the minimum value. | Ensure the correct parameter seq for third-party text control. |
| MSS.47010116 | 400 | Unsupported operation command. | Use a supported operation command. |
| MSS.47010117 | 400 | The parameter payload carried in the dialog request is empty. | Carry the correct parameter payload in the dialog request. |
| MSS.47010118 | 400 | The parameter data carried in the dialog request is empty. | Carry the correct parameter data in the dialog request. |
| MSS.47010123 | 400 | Dialog stopped. | N/A |
| MSS.47010128 | 400 | Invalid role ID of DupDub. | Check whether the configuration is correct. |
| MSS.47010129 | 400 | Invalid interaction interconnection type. | Use a correct interaction interconnection type. |
| MSS.47010130 | 400 | Empty third-party language model configuration. | Use a correct third-party language model configuration. |
| MSS.47010131 | 400 | Empty third-party language model URL. | Use a correct third-party language model URL. |
| MSS.47010132 | 400 | Unsupported application type. | Use a supported application. |
| MSS.47010133 | 400 | Dialog with the LLM failed. | Contact technical support. |
| MSS.47010134 | 400 | Invalid third-party language model URL. | Configure a valid third-party language model URL. |
| MSS.47010135 | 400 | Invalid end-of-sentence pause. | Configure a valid end-of-sentence pause. |
| MSS.47010137 | 400 | Invalid permission type. | Use a valid permission type. |
| MSS.47010140 | 400 | Invalid SIS Region. | Use a valid SIS Region. |
| MSS.47010143 | 400 | Language unsupported. |  Try with another language. |
| MSS.47010145 | 400 | Input exceeds the limit. | Please shorten it. |
| MSS.47010146 | 400 | Empty question text. | Please check and re-enter |
| MSS.47010148 | 400 | Invalid interaction type. | Please check and re-enter. |
| MSS.47010149 | 400 | Unsupported ASR type. | Configure a valid ASR type. |
| MSS.47010150 | 400 | Too many concurrent Mobvoi questions. | Try again later or contact technical support to increase the quota. |
| MSS.47010152 | 400 | Invalid extended parameter. | Carry the extended parameter in a valid format. |
| MSS.47010153 | 400 | Property not found. | No need to handle. |
| MSS.47010154 | 400 | Hold message already exists. Modify it and try again. | Modify it and try again. |
| MSS.47010155 | 400 | Too many hold messages. Contact the administrator. | Contact the administrator. |
| MSS.47010156 | 400 | Hold message not found. Contact the administrator. | Contact the administrator. |
| MSS.47010158 | 400 | Unsupported intent. Contact the administrator. | Contact the administrator. |
| MSS.47010159 | 400 | Hold message too long. Contact the administrator. | Contact the administrator. |
| MSS.47010160 | 400 | Invalid hold message type. Contact the administrator. | Contact the administrator. |
| MSS.47010163 | 400 | Application not associated with an interactive dialog room ID.  | Application not associated with an interactive dialog room ID.  |
| MSS.47010202 | 400 | SDK resources for voice wakeup not found. | Ensure that there are SDK resources for voice wakeup in the OBS bucket and the information is correct. |
| MSS.47010203 | 400 | Insufficient resources for voice wakeup in the current dialog. | Ensure that there are sufficient resources for voice wakeup. |
| MSS.47010204 | 400 | Invalid OS parameter type. | Configure the parameter osType correctly. |
| MSS.47010206 | 400 | Verification failed. Check the application information. | Verification failed. Check the application information. |
| MSS.47010208 | 400 | The application type does not match the application information. | The application type does not match the application information. Check whether the type is iFLYTEK Spark. |
| MSS.47010209 | 400 | The application type does not match the application information. | The application type does not match the application information. Check whether the type is AIUI. |
| MSS.47010211 | 400 | The dialog requires iFLYTEK app approval. | The dialog requires iFLYTEK app approval. |
| MSS.47010213 | 400 | voice config not exist or no permission |  |
| MSS.47010214 | 400 | dialog report config exist |  |
| MSS.47010215 | 400 | dialog report config not exist |  |
| MSS.47010220 | 400 | Empty smart brain configuration. | Configure the smart brain correctly. |
| MSS.47010241 | 400 | Failed to query the smart chat room | Check whether the room ID is correct or contact technical support |
| MSS.47010242 | 400 | The role does not exist | Check whether the role ID is correct. |
| MSS.47010243 | 400 | The billing mode is not client tokens, which does not match the large language model of the interaction assistant. | The billing mode please select client tokens |
| MSS.47010245 | 400 | The room id is not same with the room id which associate with the robot | Check whether the operation is correct or contact technical support.  |
| MSS.47015007 | 400 | The application type of the dialog task is not third-party control. | Set the application type of the dialog task to third-party control. |
| MSS.47015008 | 400 | The application type of the dialog task is AIUI but does not match the configured application information. | Check whether the application type matches the application information. |
| MSS.47015009 | 400 | The application type of the dialog task is iFLYTEK Spark but does not match the configured application information. | Check whether the application type matches the application information. |
| MSS.47015011 | 400 | Media service address is empty. | Contact technical support to locate and rectify the fault. |
| MSS.47015016 | 400 | Text for avatar control too long. | Text for avatar control too long. |
| MSS.47015018 | 400 | Mobvoi ASR authentication failed. | Check whether the account and AppSecret are correct.  |
| MSS.47015019 | 400 | Waiting for audio streams timed out. | Check whether the mic can pick up sound.  |
| MSS.47015023 | 400 | text question param length is too long |  |
| MSS.47015025 | 400 | Third-party audio driver failed. The audio length exceeds the maximum | Ensure that the audio data is of the correct length. |
| MSS.47015026 | 400 | Third-party audio driver failed. The sample rate is less than the minimum value | Use the correct sampling rate |
| MSS.47015027 | 400 | Third-party audio driver failed. The sample rate is greater than the maximum value | Use the correct sampling rate. |
| MSS.47015028 | 400 | sis service not subscribe | Speech Interaction Service (SIS) not enabled. Enable it on the console.  |
| MSS.47030001 | 400 | Knowledge base not found. | Query with a valid knowledge base ID. |
| MSS.47030004 | 400 | Duplicate knowledge base ID bound to the role. | Do not bind a duplicate knowledge base ID to the role. |
| MSS.47030005 | 400 | Duplicate knowledge base type bound to the role. | Do not bind a duplicate knowledge base type to the role. |
| MSS.47030006 | 400 | Unsupported knowledge base type. | Use a valid knowledge base type. |
| MSS.47030007 | 400 | The knowledge base type does not match. | Bind a knowledge base ID with a matched knowledge base type. |
| MSS.47030008 | 400 | Q&A library name already exists. | Use a new Q&A library name. |
| MSS.47030009 | 400 | Too many Q&A libraries. | Reduce the number of Q&A libraries. |
| MSS.47030010 | 400 | Too many Q&A pairs. | Reduce the number of Q&A pairs. |
| MSS.47030011 | 400 | Q&A pair not found. | Use a correct Q&A pair ID. |
| MSS.47030013 | 400 | Empty Q&A pair ID. | Use a correct Q&A pair ID. |
| MSS.47030014 | 400 | Too many similar questions. | Reduce the number of similar questions. |
| MSS.47030015 | 400 | Standard question already exists. | Each standard question should be unique. |
| MSS.47030016 | 400 | The Q&A pair is not belong to the Q&A library | Leave the Q&A pair ID blank or enter a correct Q&A pair ID. |
| MSS.47030018 | 400 | Similar question too long. | Shorten the similar question. |
| MSS.47030019 | 400 | Invalid format of the similar question. | Set the similar question in a valid format. |
| MSS.47030020 | 400 | Similar question already exists. | Each similar question should be unique. |
| MSS.47030021 | 400 | The standard question and similar question are the same. | The standard question and similar question cannot be the same. |
| MSS.47030022 | 400 | Empty Q&A pair list. | Provide correct Q&A pair information in the list. |
| MSS.47030023 | 400 | Too many Q&A pairs in the list. | Reduce the number of Q&A pairs in the list. |
| MSS.47030024 | 400 | Import the Q&A pair failed. | Contact technical support. |
| MSS.47030025 | 400 | Delete the knowledge base failed. | Contact technical support. |
| MSS.47030026 | 400 | Delete the Q&A pair failed. | Contact technical support. |
| MSS.47030027 | 400 | The configuration failed the review due to sensitive information in the input content. | Modify the configuration and delete sensitive information. |
| MSS.47030041 | 400 | Too many roles. | Reduce the number of roles. |
| MSS.47030042 | 400 | Role not found. | Use a correct role ID. |
| MSS.47030043 | 400 | No permission to access the role configuration. | Access the role configuration of the current tenant. |
| MSS.47030044 | 400 | Role service configuration for this language already exists. | Provide the role service configuration for another language. |
| MSS.47030045 | 400 | Role service configuration not found. | Enter a valid role service configuration ID. |
| MSS.47030047 | 400 | The role name already exists | Configure an role name that does not exist. |
| MSS.47030048 | 400 | The count of question answer library with role business exceeds the upper limit | The number of Q&A libraries associated with the role business cannot exceed the upper limit. |
| MSS.47030049 | 400 | The count of document library with role business exceeds the upper limit | The number of document libraries associated with the interaction assistant cannot exceed the upper limit |
| MSS.47030050 | 400 | Duplicate role business language exist | The language associated with the service configuration of the role must be unique |
| MSS.47030051 | 400 | role prompt is empty | Configure a correct prompt word for the role. |
| MSS.47030053 | 400 | The language of the role service configuration does not match the knowledge base language. | Associate the role service configuration with a knowledge base that matches the language. |
| MSS.47030064 | 400 | Unsupported language type. | Use a supported language type. |
| MSS.47030065 | 400 | Document library name already exists. | Use a new document library name. |
| MSS.47030066 | 400 | Too many knowledge bases. | Reduce the number of knowledge bases. |
| MSS.47030070 | 400 | Empty file. | Upload a valid file. |
| MSS.47030071 | 400 | Invalid file name. | Use a valid file name. |
| MSS.47030072 | 400 | Invalid file format. | Use a valid file type. |
| MSS.47030073 | 400 | Invalid file size. | Check the file size. |
| MSS.47030074 | 400 | File already exists. | Select another file. |
| MSS.47030075 | 400 | File not found. | Contact technical support. |
| MSS.47030077 | 400 | File upload failed. | Contact technical support. |
| MSS.47030078 | 400 | Invalid Excel file format. | Select another file. |
| MSS.47030079 | 400 | Invalid number of rows in the Excel file. | Check the number of rows in the file. |
| MSS.47030080 | 400 | Cannot modify or delete the document because the document is being parsed by segment | Try again later. |
| MSS.47030081 | 400 | Document segmentation task not found. | Contact technical support. |
| MSS.47030082 | 400 | Document preview failed. | Contact technical support. |
| MSS.47030083 | 400 | document segment start failed | Contact technical support. |
| MSS.47030084 | 400 | File content is empty | Select the correct document. |
| MSS.47030085 | 400 | The count of document exceeds the upper limit | Contact technical support. |
| MSS.47030086 | 400 | document segment param chunkType invalid | Set the parameters correctly. |
| MSS.47030087 | 400 | document segment param separators invalid | Contact technical support. |
| MSS.47030088 | 400 | update document segment info failed | Contact technical support. |
| MSS.47030089 | 400 | document segment not support edit | Contact technical support. |
| MSS.47030090 | 400 | list document segment info failed | Contact technical support. |
| MSS.47030091 | 400 | Delete document segment failed. | Contact technical support. |
| MSS.47030100 | 400 | Too many LLM configurations. | Reduce the number of LLM configurations. |
| MSS.47030101 | 400 | LLM configuration name already exists. | Use a new LLM configuration name. |
| MSS.47030102 | 400 | Invalid LLM URL format. | Configure the LLM URL in a valid format. |
| MSS.47030103 | 400 | The foundation model address is not configured. | Check the foundation model address or contact technical support. |
| MSS.47030105 | 400 | The large language model config has beed used by role | Cancel the association between the large language model configuration and the interaction assistant role. |
| MSS.47030106 | 400 | Failed to chat with large language model | Check whether the interaction assistant configuration is correct. |
| MSS.47030107 | 400 | The large language model config id is empty | Enter a correct large language model configuration ID. |
| MSS.47030110 | 400 | The count of plugin config exceeds the upper limit | The number of configured plug-ins cannot exceed the upper limit. |
| MSS.47030111 | 400 | The plugin provider already exists | Select a plug-in configuration vendor that has not been configured |
| MSS.47030112 | 400 | Invalid plugin provider | Configure a correct plug-in configuration vendor. |
| MSS.47030113 | 400 | Invalid plugin address | Configure the correct plug-in configuration address |
| MSS.47030114 | 400 | The plugin is not configured. | Check the plug-in configuration or contact technical support. |
| MSS.47030116 | 400 | Duplicate plugin config type exist | The interaction assistant role cannot be associated with duplicate plug-in configuration types |
| MSS.47030117 | 400 | The plugin config id is empty | Enter a correct plug-in configuration ID |
| MSS.47030118 | 400 | Invalid plugin type | Configure a correct plug-in configuration type |
| MSS.47030119 | 400 | The weather query plugin is not support | Select the correct weather plug-in |
| MSS.47030120 | 400 | The web search plugin is not support | Select the correct network search plug-in. |
| MSS.47030121 | 400 | The default weather query plugin is not support | Contact technical support |
| MSS.47030122 | 400 | The default web search plugin is not support | Contact technical support |
| MSS.47030130 | 400 | The count of mcp server configuration exceeds the upper limit | The count of MCP servers configuration cannot exceed the upper limit |
| MSS.47030131 | 400 | The mcp server configuration name already exists | Use an MCP server configuration name that does not exist |
| MSS.47030132 | 400 | Invalid mcp server address | Enter the MCP server address in the correct format |
| MSS.47030133 | 400 | The mcp server does not exist | Enter a correct MCP server ID |
| MSS.47030136 | 400 | Duplicate mcp server id exist | Set the MCP server ID correctly |
| MSS.47030140 | 400 | the instruction library name is already exist | Configure the non-existent instruction library name |
| MSS.47030141 | 400 | The count of instruction library exceeds the upper limit | The number of configured instruction library cannot exceed the upper limit. |
| MSS.47030142 | 400 | The instruction library does not exist | Enter a correct instruction library ID. |
| MSS.47030145 | 400 | the instruction name is already exist | Configure the non-existent instruction name |
| MSS.47030146 | 400 | The count of instruction exceeds the upper limit | The number of instructions cannot exceed the maximum. |
| MSS.47030147 | 400 | Duplicate instruction reply words exist | Do not configure duplicate instruction response communication script |
| MSS.47030148 | 400 | Duplicate instruction reply words language exist | Do not configure duplicate instruction to reply to the communication script language |
| MSS.47030149 | 400 | The count of instruction reply words exceeds the upper limit | The number of instruction response communication script cannot exceed the upper limit |
| MSS.47030150 | 400 | The length of instruction reply words exceed max value | The length of the instruction response communication script cannot exceed the upper limit |
| MSS.47030151 | 400 | The instruction does not exist | Enter a correct instruction ID |
| MSS.47030153 | 400 | Duplicate instruction slot name exist | Configure the non-existent instruction slot name |
| MSS.47030154 | 400 | Duplicate instruction slot knowledge library language exist | Do not configure the same instruction slot knowledge base language |
| MSS.47030155 | 400 | The instruction slot knowledge library language does not match with knowledge library language | The language of the knowledge base in the instruction slot must match the language of the selected knowledge base. |
| MSS.47030160 | 400 | Failed to query the smart chat quotas | Please try again or contact technical support |
| MSS.47030161 | 400 | The resource type is not contain AI_CHAT_BASIC_EXTEND, which does not match the large language model of the interaction assistant | Subscribe to the intelligent interaction basic (extended) resource. |
| MSS.47040010 | 400 | Knowledge base not found. | Use a valid knowledge base ID. |
| MSS.47040012 | 400 | The knowledge base type does not match. | Use a valid knowledge base type. |
| MSS.47040013 | 400 | Empty Q&A pair list. | Provide correct Q&A pair information in the list. |
| MSS.47040014 | 400 | Too many Q&A pairs in the list. | Reduce the number of Q&A pairs in the list. |
| MSS.47040015 | 400 | Too many questions in the list. | Reduce the number of questions in the list. |
| MSS.47040016 | 400 | Import the Q&A pair failed. | Contact technical support. |
| MSS.47040040 | 400 | The language is not configured in the interaction assistant. | Contact the administrator to add it in the AI assistant. |
| MSS.47040041 | 400 | Interactive assistant not found. | Configure one or contact technical support. |
| MSS.47040050 | 400 | Query the embedding failed due to the empty query. | Provide the correct query information. |
| MSS.60010007 | 400 | Original preview file not found. | Check the reason why the file was not found. |
| MSS.60010008 | 400 | Uploaded preview image too large. | Upload an image of lower resolution. |
| MSS.60010009 | 400 | Too many previews generated in a day. | Wait until the restriction is lifted. |
| MSS.60010010 | 400 | Too many ongoing preview tasks. | Wait until other tasks are completed. |
| MSS.60020007 | 400 | Create a training task in JSS failed. | Check the exception details. |
| MSS.00020002 | 401 | Token parsing failed. | Obtain the token of the IAM account again and try again. |
| MSS.00020010 | 401 | Only an administrator can call the administrator URL. | Apply for becoming an administrator. |
| MSS.00022007 | 401 | The account is blacklisted and the API calling is restricted. | Contact the operations personnel to remove the account from the blacklist. |
| MSS.00023001 | 401 | The parameters in the token are invalid or the required permissions are insufficient. | Check whether the account token is normal and whether the account token has the corresponding permissions. |
| MSS.00023003 | 401 | The account is frozen or restricted. | Check whether the account is restricted. If you have any questions, contact technical support. |
| MSS.20010039 | 401 | Report livestreaming authentication failed. | Contact technical support. |
| MSS.20010054 | 401 | Livestreaming reporting event has expired. | Contact technical support. |
| MSS.20010077 | 401 | The authentication information of the livestreaming reporting event has expired for a long time and cannot be updated. | Contact technical support. |
| MSS.20050023 | 401 | WebSocket API authentication failed. | Check the authentication information. |
| MSS.47010043 | 401 | Activation code authentication failed. | Enter the activation code again. |
| MSS.47010046 | 401 | Authentication using a one-off authentication code failed. | Enter the activation code again. |
| MSS.47010105 | 401 | Invalid authentication token. | Please try again.  |
| MSS.47010127 | 401 | Mobvoi authentication failed. | Check whether the account and AppSecret are correct. |
| MSS.47015013 | 401 | Check the authentication information. | Authentication failed. Check whether the authentication information is correct. |
| MSS.00020006 | 403 | The project ID in the token does not match that in the path. | Check whether the token and project ID in the API call belong to the same user project. |
| MSS.00020009 | 403 | Invalid parameters. | Refer to the API document to check parameters. |
| MSS.00020011 | 403 | Insufficient purchased resource quantity or quota. | 1. Check whether the purchased resources are sufficient.
2. Check whether the allocated quota is sufficient. |
| MSS.00022001 | 403 | Insufficient virtual avatar image modeling quota. | Increase the virtual avatar image modeling quota. |
| MSS.00022002 | 403 | Insufficient visual motion capture time. | Check the resource quantity. |
| MSS.00022003 | 403 | Insufficient livestream quota. | Check the resource quantity. |
| MSS.00022004 | 403 | Insufficient video production quota. | Check the resource quantity. |
| MSS.00022005 | 403 | Insufficient TTSA content. | Check the resource quantity. |
| MSS.00022006 | 403 | About to expire. | Check the resource quantity. |
| MSS.00022008 | 403 | You have not signed the privacy statement for your account. | Sign the privacy statement before calling the API. |
| MSS.00022009 | 403 | IAM account frozen. | Check whether the IAM account is frozen. |
| MSS.00022010 | 403 | The IAM account has not completed real-name authentication. | Complete real-name authentication for the account. |
| MSS.00024001 | 403 | You do not have the permission to call the API. | Check whether the account has the permission to call the API. If not, contact the operations personnel to apply for the permission. |
| MSS.00024002 | 403 | Quota not found. | Contact technical support. |
| MSS.00024003 | 403 | App user authentication failed. | Contact technical support. |
| MSS.00025005 | 403 | SP permission not found. | Assign the user the SP permission. |
| MSS.20010056 | 403 | Too many ongoing virtual avatar video production tasks. Try again later. | Try again later. |
| MSS.20010065 | 403 | Insufficient livestream quota of the current tenant. | Contact technical support or purchase a livestreaming package. |
| MSS.20010075 | 403 | Insufficient intelligent interaction quota. | Contact technical support or purchase an intelligent interaction package. |
| MSS.20010076 | 403 | Intelligent interaction task has expired. | Task has expired. |
| MSS.20010082 | 403 | Edit the preset template failed. | Check whether you have the administrator permissions. |
| MSS.20010091 | 403 | Too many ongoing photo-based virtual avatar video production tasks. Try again later. | Try again later. |
| MSS.20010092 | 403 | Too many ongoing virtual avatar business card video production tasks. Try again later. | Try again later. |
| MSS.20010115 | 403 | Contact the administrator to add you to the whitelist of photo-based virtual avatar video production. | Contact technical support. |
| MSS.20010116 | 403 | Contact the administrator to add you to the whitelist of virtual avatar business card video production. | Contact technical support. |
| MSS.20010132 | 403 | Insufficient business card quota of the current tenant. | Purchase more quota. |
| MSS.20010133 | 403 | Insufficient virtual avatar video production quota of the current tenant. | Purchase more quota. |
| MSS.20010135 | 403 | Too many concurrent dialogs. | Check the number of ongoing tasks and the concurrency configuration. |
| MSS.20010139 | 403 | Insufficient tenant resources. | Purchase more quota. |
| MSS.20010154 | 403 | No livestream resources available. | Purchase more quota. |
| MSS.41000012 | 403 | Too many concurrent tasks. | Submit a new task after the previous task is complete. |
| MSS.41000023 | 403 | Insufficient resources. | Purchase resources. |
| MSS.47010009 | 403 | No permission | Check whether the operation is correct or contact technical support.  |
| MSS.47010023 | 403 | No permission to access the skill configuration. | Access the skill configuration of the current tenant. |
| MSS.47010028 | 403 | No permission to access the Q&A pair configuration. | Access the Q&A pair configuration of the current tenant. |
| MSS.47010031 | 403 | No permission to access the question configuration. | Access the question configuration of the current tenant. |
| MSS.47010035 | 403 | No permission to view application configuration. | Check whether the operation is correct or contact technical support.  |
| MSS.47010042 | 403 | No permission to access the activation code configuration. | Access the activation code configuration of the current tenant. |
| MSS.47010044 | 403 | Too many activation code authentication failures. This operation is not allowed currently. | Try again later. |
| MSS.47010045 | 403 | Activation code expired. | Obtain a new one. |
| MSS.47010047 | 403 | Too many failures of authentication using a one-off authentication code. This operation is not allowed currently. | Try again later. |
| MSS.47010058 | 403 | No permission for this agency operation. | Use an account with the Security Administrator permission. |
| MSS.47010061 | 403 | No permission to access the greeting configuration. | Access the greeting configuration of the current tenant. |
| MSS.47010063 | 403 | No permission to view the dialog information. | Check whether the operation is correct or contact technical support.  |
| MSS.47010067 | 403 | No permission to access the frequently asked question configuration. | Access the frequently asked question configuration of the current tenant. |
| MSS.47010088 | 403 | No permission to access this tenant ID. | Use a valid tenant ID. |
| MSS.47010142 | 403 | No permission to use this application type. | Use a valid application type. |
| MSS.47010144 | 403 | Not in text mode. | Switch to text mode and try again.  |
| MSS.47010147 | 403 | Text Q&A is not allowed in the current status. | Stop the virtual human from replying or wake it up before asking a new question.  |
| MSS.47010151 | 403 | Too many log files to upload. |  Try again later.  |
| MSS.47010157 | 403 | No permission to configure a hold message. Contact the administrator. | Contact the administrator. |
| MSS.47010210 | 403 | The verification service is busy. Please try again later. | The verification service is busy. Please try again later. |
| MSS.47010244 | 403 | You do not have the permission to access the interactive assistant information | Check whether the operation is correct or contact technical support |
| MSS.47015005 | 403 | Too many WebSocket connections. | Contact technical support. |
| MSS.47015006 | 403 | Too many WebSocket connections of the instance. | Contact technical support. |
| MSS.47015010 | 403 | Selected application type is not supported.  | Check the selected application type or driver mode.  |
| MSS.47015014 | 403 | There is ongoing text control. Please wait. | There is ongoing text control. Please wait. |
| MSS.47015015 | 403 | ASR is unavailable due to arrears.  |  Contact the administrator. |
| MSS.47015017 | 403 | Not supported by the third-party driver. Try with the driver API. | Not supported by the third-party driver. Try with the driver API. |
| MSS.47015022 | 403 | No permission to access the mcp server configuration | Access the MCP server interconnection configuration of the current tenant. |
| MSS.47030002 | 403 | No permission to access the knowledge base configuration. | Access the knowledge base configuration of the current tenant. |
| MSS.47030003 | 403 | The knowledge base has been used by a role. | Unbind the knowledge base from the role. |
| MSS.47030012 | 403 | No permission to access the Q&A pair configuration. | Access the Q&A pair configuration of the current tenant. |
| MSS.47030046 | 403 | No permission to access the role service configuration. | Access the role service configuration of the current tenant. |
| MSS.47030068 | 403 | No permission to access the document library configuration. | Access the document library configuration of the current tenant. |
| MSS.47030076 | 403 | No permission to perform file operations. | Contact technical support. |
| MSS.47030104 | 403 | No permission to access. | Check whether the configuration is correct. |
| MSS.47030115 | 403 | No permission to access. | Check whether the configuration is correct. |
| MSS.47030123 | 403 | The plugin config has beed used by role | Please disassociate the plug-in configuration from the interaction assistant role |
| MSS.47030134 | 403 | No permission to access the mcp server configuration | Access the MCP server configuration of the tenant |
| MSS.47030135 | 403 | The mcp server configuration has been used by role | Cancel the association between the MCP server configuration and the interaction assistant role |
| MSS.47030143 | 403 | No permission to access the instruction library configuration | Access the instruction library configuration of the tenant. |
| MSS.47030144 | 403 | The instruction library has been used by role | Delete the instruction library association configuration from the assistant |
| MSS.47030152 | 403 | No permission to access the instruction configuration | Access the command instruction of the tenant |
| MSS.47030156 | 403 | The knowledge library has beed used by instruction slot | Delete the knowledge base association configuration of the instruction slot. |
| MSS.47040011 | 403 | No permission to access the knowledge base configuration. | Access the knowledge base configuration of the current tenant. |
| MSS.47040042 | 403 | No permission to access. | Check whether the configuration is correct. |
| MSS.10001001 | 404 | Asset not found. | Check the asset metadata or add an asset. |
| MSS.10001004 | 404 | Asset file not found. | Check the asset metadata or add an asset file. |
| MSS.10001011 | 404 | Main asset file not found. | Check the main asset file. |
| MSS.20010009 | 404 | Task not found. | Trigger a new video compositing task. |
| MSS.20010079 | 404 | Input ID not found. | Check the input parameter. |
| MSS.41000003 | 404 | Training task not found. | Check whether the task ID is correct. |
| MSS.20010011 | 429 | Too many video production tasks. Create a task later. | Create a video production task later. |
| MSS.20010035 | 429 | Insufficient livestream resources. | Insufficient livestream resources. Contact technical support. |
| MSS.20010102 | 429 | Insufficient worker quota. | Insufficient livestream resources. Contact technical support. |
| MSS.20050025 | 429 | Asynchronous language task creation reaches the rate limit. | Try again later. |
| MSS.47010004 | 429 | Too many requests.  | Try again later. |
| MSS.47015032 | 429 | too many text drive request |  |
| MSS.00020001 | 500 | Internal server error. | Contact technical support. |
| MSS.00020007 | 500 | Obtain lock failed. | Contact technical support. |
| MSS.00021002 | 500 | CBC order not found. | Contact technical support. |
| MSS.00021003 | 500 | Resource to be unfrozen does not exist. | Contact technical support. |
| MSS.00021004 | 500 | Resource to be deleted does not exist. | Contact technical support. |
| MSS.00021005 | 500 | CBC unfreezing failed. | Contact technical support. |
| MSS.00021006 | 500 | CBC deletion failed. | Contact technical support. |
| MSS.00021008 | 500 | CBC resource unavailable. | Contact technical support. |
| MSS.00021009 | 500 | Resource not found. | Contact technical support. |
| MSS.00021010 | 500 | Resource to be frozen does not exist. | Contact technical support. |
| MSS.00021011 | 500 | Resource type not found. | Contact technical support. |
| MSS.00021012 | 500 | CBC subscription failed. | Contact technical support. |
| MSS.00021014 | 500 | IAM calling error. | Contact technical support. |
| MSS.00021015 | 500 | Generate the certificate failed. | Contact technical support. |
| MSS.00021016 | 500 | Token verification failed. | Obtain a valid token. |
| MSS.00021101 | 500 | Call the CBC API failed. | Contact technical support. |
| MSS.00021103 | 500 | Call the SMN API failed. | Contact technical support. |
| MSS.00021104 | 500 | Freeze the deposit failed. | Top up the account. |
| MSS.00021105 | 500 | Risk control verification failed. | Contact technical support. |
| MSS.000212001 | 500 | Clear DAC resources failed. | Contact technical support. |
| MSS.000212002 | 500 | Set asset quota in DAC failed. | Contact technical support. |
| MSS.000212004 | 500 | Set VdsQuotas in CJMS failed. | Contact technical support. |
| MSS.000212005 | 500 | Request BLS failed. | Contact technical support. |
| MSS.000212006 | 500 | The CJMS usage reaches the upper limit. | Contact technical support. |
| MSS.000212007 | 500 | Set the MPS quota failed. | Contact technical support. |
| MSS.000212008 | 500 | Set the quota on VCMS failed. | Contact technical support. |
| MSS.000212009 | 500 | Set the quota on DHTM failed. | Contact technical support. |
| MSS.00025007 | 500 | Customer information not found. | Log in to the MetaStudio console. |
| MSS.00025009 | 500 | User associated with an SP. | Unbind the user from the original SP. |
| MSS.00025010 | 500 | The tenant is already an SP. | Remove the SP permission of the user. |
| MSS.10000004 | 500 | Public communication failure. | Contact technical support. |
| MSS.10000032 | 500 | Read the video review result failed. | Contact technical support. |
| MSS.10000101 | 500 | An IAM service error occurred. | Contact technical support. |
| MSS.10000102 | 500 | An OBS service error occurred. | Contact technical support. |
| MSS.10000103 | 500 | A content moderation service error occurred. | Contact technical support. |
| MSS.10000104 | 500 | A CAS service error occurred. | Contact technical support. |
| MSS.10000105 | 500 | A DAP service error occurred. | Contact technical support. |
| MSS.10010011 | 500 | Invalid image content. | Use a compliant image. |
| MSS.10010012 | 500 | The text contains sensitive content. | Use compliant text. |
| MSS.10010013 | 500 | Handling timed out. | Contact technical support. |
| MSS.10010014 | 500 | The task timed out or does not exist. | Contact technical support. |
| MSS.10010015 | 500 | Invalid file type. | Upload a file of a valid type. |
| MSS.10010016 | 500 | Too many PowerPoint slides. | Reduce the number of PowerPoint slides to upload. |
| MSS.10010017 | 500 | Command execution failed. | Contact technical support. |
| MSS.10010018 | 500 | Thumbnail conversion failed. | Contact technical support. |
| MSS.10010020 | 500 | File not found. | Contact technical support. |
| MSS.20010001 | 500 | The name contains special characters. | Remove invalid characters from the name. |
| MSS.20010003 | 500 | No template matched. | Check whether the enumeration is correct. |
| MSS.20010006 | 500 | Text failed the review. | Contact technical support. |
| MSS.20010007 | 500 | Sensitive words included. | Remove sensitive words from the script. |
| MSS.20010010 | 500 | DAC query failed. | Contact technical support. |
| MSS.20010012 | 500 | The scene does not support the presentation material. | Check the scene tag. |
| MSS.20010013 | 500 | The role model does not match the action. | Check whether the role model and action have the same style_id. |
| MSS.20010014 | 500 | Presentation material not found. | Presentation material permanently deleted. |
| MSS.20010015 | 500 | XML file parsing failed. | The text contains unclosed XML tags. |
| MSS.20010017 | 500 | The script name and video task name contain sensitive words. | Check the script name. |
| MSS.20010018 | 500 | DHMS query failed. | Contact technical support. |
| MSS.20010019 | 500 | The video name asset_name contains invalid characters. | Modify the asset_name field. |
| MSS.20010020 | 500 | Use a valid scene (SCENE) asset. | Use a valid scene (SCENE) asset. |
| MSS.20010021 | 500 | Use a valid model (HUMAN_MODEL) asset. | Use a valid model (HUMAN_MODEL) asset. |
| MSS.20010022 | 500 | Use a valid action (ANIMATION) asset. | Use a valid action (ANIMATION) asset. |
| MSS.20010023 | 500 | Video being composited... | The video is being composited. |
| MSS.20010024 | 500 | Confirm the file upload failure (internally). | Contact technical support. |
| MSS.20010026 | 500 | Audio file in the script does not exist. | Check whether the audio file has been uploaded. |
| MSS.20010027 | 500 | The virtual avatar task must contain shoo_scripts. | The virtual avatar task must contain shoo_scripts. |
| MSS.20010030 | 500 | The livestream name contains invalid characters. | Change the live room name. |
| MSS.20010032 | 500 | The livestream description contains sensitive words. | Modify the live room description. |
| MSS.20010033 | 500 | The script description contains sensitive words. | Remove sensitive words from the script. |
| MSS.20010034 | 500 | The script paragraph title contains sensitive words. | Remove sensitive words from the paragraph title. |
| MSS.20010036 | 500 | There are ongoing livestreaming tasks in the live room. | There are ongoing livestreaming tasks in the live room. |
| MSS.20010037 | 500 | The livestreaming task has expired. | The livestreaming task has expired. |
| MSS.20010038 | 500 | The livestream rule contains sensitive words. | Remove sensitive words from the rule. |
| MSS.20010040 | 500 | NATS message sending failed. | Contact technical support. |
| MSS.20010041 | 500 | NATS message subscription failed. | Contact technical support. |
| MSS.20010042 | 500 | NATS message deletion failed. | Contact technical support. |
| MSS.20010043 | 500 | NATS internal error. | Contact technical support. |
| MSS.20010044 | 500 | Virtual avatar asset unavailable. | Virtual avatar asset unavailable. Replace the asset. |
| MSS.20010046 | 500 | Livestreaming task not found. | Livestreaming task not found. |
| MSS.20010047 | 500 | Asset not found. | Asset not found. |
| MSS.20010048 | 500 | The task is not in the WAITING status and cannot be operated. | The task is not in the WAITING status and cannot be operated. |
| MSS.20010049 | 500 | the image type to be uploaded does not meet the requirements | the image type to be uploaded does not meet the requirements |
| MSS.20010050 | 500 | Invalid asset information. Check the virtual avatar ID. | Invalid asset information. Check the virtual avatar ID. |
| MSS.20010051 | 500 | The livestreaming task does not exist or has expired. | The livestreaming task does not exist or has expired. |
| MSS.20010052 | 500 | Modify the script failed. | Contact technical support. |
| MSS.20010053 | 500 | Invalid command. Check the parameter command. | Check the parameter command. |
| MSS.20010055 | 500 | The reply contains sensitive words. | Remove sensitive words from the reply. |
| MSS.20010057 | 500 | Too many overlays of images, videos, and the model. | Too many overlays of images, videos, and the model. |
| MSS.20010058 | 500 | An avatar model must be overlaid. | An avatar model must be overlaid. |
| MSS.20010059 | 500 | The livestreaming task does not exist or has expired. | The livestreaming task does not exist or has expired. |
| MSS.20010060 | 500 | Request TMS failed. | Contact technical support. |
| MSS.20010068 | 500 | Download external assets failed. | Contact technical support. |
| MSS.20010069 | 500 | Live room unavailable. | Contact technical support. |
| MSS.20010071 | 500 | Asset unavailable. | Contact technical support. |
| MSS.20010072 | 500 | Too many script pages. | Reduce the number of script pages. |
| MSS.20010078 | 500 | Livestream callback failed. | Contact technical support. |
| MSS.20010080 | 500 | Content review failed. | Contact technical support. |
| MSS.20010081 | 500 | Create the script preview image failed. | Contact technical support. |
| MSS.20010085 | 500 | The current model is of 1080p and cannot be used in a 4K video. | The current model is of 1080p and cannot be used in a 4K video. |
| MSS.20010086 | 500 | text_config cannot be null when text control is used. | text_config cannot be null when text control is used. |
| MSS.20010088 | 500 | Load the language to check failed. | Contact technical support. |
| MSS.20010089 | 500 | The uploaded text is empty. | Check whether the text is entered. |
| MSS.20010090 | 500 | Read the language failed. | Contact technical support. |
| MSS.20010094 | 500 | Read the stream of external assets failed. | Contact technical support. |
| MSS.20010095 | 500 | The external asset is not completely downloaded. | Contact technical support. |
| MSS.20010096 | 500 | The model ID cannot be empty. | The model ID cannot be empty. |
| MSS.20010097 | 500 | The photo cannot be empty. | The photo cannot be empty. |
| MSS.20010098 | 500 | A non-2D model is used. | A non-2D model is used. |
| MSS.20010099 | 500 | The livestreaming task is not in the running status. The task ID is *** and the status is ***. | The livestreaming task is not in the running status. The task ID is *** and the status is ***. |
| MSS.20010100 | 500 | Interaction rule library not found. The room name is ****. | Check whether the parameters are correct. |
| MSS.20010111 | 500 | The audio asset does not exist or is unavailable. | Check the audio information. |
| MSS.20010112 | 500 | Content for text control cannot be empty. | Content for text control cannot be empty. |
| MSS.20050012 | 500 | Generate the preview audio failed. | Contact technical support. |
| MSS.20050028 | 500 | The algorithm side returns a failure message. | Contact technical support. |
| MSS.20050032 | 500 | TTS returns a failure message. | Contact technical support. |
| MSS.20050033 | 500 | DupDub returns a failure message. | Contact technical support. |
| MSS.20050034 | 500 | TTS failed. | Contact technical support. |
| MSS.41000005 | 500 | Automatic identity authentication failed. | Check whether the person in the video is the ID card owner. |
| MSS.41000007 | 500 | Invalid training video duration. | Check the uploaded video. |
| MSS.41000015 | 500 | Obtain the OBS uploadid failed. | Resubmit the task or contact technical support. |
| MSS.41000016 | 500 | Asset query failed. | Check whether the trained model is deleted or contact technical support. |
| MSS.41000017 | 500 | Asset update failed. | Check whether the model is deleted or contact technical support. |
| MSS.41000019 | 500 | Obtain the instance lock failed. | Check whether Redis is abnormal. |
| MSS.42000001 | 500 | Internal error. | Contact technical support. |
| MSS.42000002 | 500 | TTS failed. | Check the timbre permission and configuration. |
| MSS.42000003 | 500 | Model loading failed. | Check whether the model file is valid. |
| MSS.42000005 | 500 | Invalid action file. | Check whether the action file is valid. |
| MSS.42000007 | 500 | Virtual human inference failed. | Contact technical support. |
| MSS.42001001 | 500 | Decompress the model file failed. | Check whether the model file is in ZIP format. |
| MSS.42001002 | 500 | Invalid audio file format. | Check whether the audio file format is valid. |
| MSS.42001003 | 500 | Mask file not found. | Check whether the mask file is valid. |
| MSS.42001004 | 500 | Abnormal ORI file of the 4K model. | Check whether the ORI file of the 4K model. |
| MSS.42001005 | 500 | Audio length is 0. | Check whether the text matches the timbre or whether the audio length is 0. |
| MSS.45001000 | 500 | Internal service error. | Contact technical support. |
| MSS.45001001 | 500 | TTS request failed. | Contact technical support. |
| MSS.45001002 | 500 | Join the RTC room failed. | Contact technical support. |
| MSS.45001004 | 500 | HuBERT Base model not found. | Contact technical support. |
| MSS.45001005 | 500 | Model initialization failed. | Contact technical support. |
| MSS.45001006 | 500 | Inference error. | Contact technical support. |
| MSS.45001007 | 500 | Parse the task information provided by MPS failed. | Contact technical support. |
| MSS.45001008 | 500 | Invalid model file type. | Contact technical support. |
| MSS.47000001 | 500 | Internal service error. | Contact technical support. |
| MSS.47000002 | 500 | Abnormal inference service. | Contact technical support. |
| MSS.47000003 | 500 | An error occurred during task preparation. | Contact technical support. |
| MSS.47000004 | 500 | Model loading failed. | Contact technical support. |
| MSS.47000005 | 500 | Join the RTC room failed. | Contact technical support. |
| MSS.47000006 | 500 | Abnormal manager service. | Contact technical support. |
| MSS.47000007 | 500 | An external command is received to end the task. | Contact technical support. |
| MSS.47000008 | 500 | Execute the command for subscription failed. | Contact technical support. |
| MSS.47000009 | 500 | Inference status timed out. | Contact technical support. |
| MSS.47000010 | 500 | Abnormal ICS service. | Contact technical support. |
| MSS.47010002 | 500 | RPC request command not found. | Check whether the operation is correct or contact technical support.  |
| MSS.47010003 | 500 | System handling failed. | Check whether the operation is correct or contact technical support.  |
| MSS.47010005 | 500 | Query the tenant information failed. | N/A |
| MSS.47010006 | 500 | Resource has expired and dialog task has been disabled. | Renew the resource to continue the dialog. |
| MSS.47010007 | 500 | Read data failed. | Contact technical support. |
| MSS.47010008 | 500 | Task stopped because data has been cleared after tenant deregistration. | N/A |
| MSS.47010025 | 500 | Create the Q&A pair topic ID failed. | Contact technical support. |
| MSS.47010036 | 500 | Export the skill configuration failed. | Contact technical support. |
| MSS.47010037 | 500 | Start intelligent interaction task failed. | Contact technical support. |
| MSS.47010038 | 500 | End intelligent interaction task failed. | Contact technical support. |
| MSS.47010039 | 500 | Query intelligent interaction task failed. | Contact technical support. |
| MSS.47010040 | 500 | Update the intelligent interaction task failed. | Contact technical support. |
| MSS.47010048 | 500 | Generate the slider verification code failed. | Check whether the operation is correct or contact technical support.  |
| MSS.47010053 | 500 | Create the agency failed. | Contact technical support. |
| MSS.47010055 | 500 | Query agencies failed. | Contact technical support. |
| MSS.47010056 | 500 | Query tenant IDs failed. | Contact technical support. |
| MSS.47010070 | 500 | Content review failed. | Contact technical support. |
| MSS.47010083 | 500 | Delete the agency failed. | Contact technical support. |
| MSS.47010100 | 500 | Internal error. | Contact technical support. |
| MSS.47010101 | 500 | Parse message failed. | Check whether the operation is correct or contact technical support.  |
| MSS.47010104 | 500 | Request to third-party application timed out. | Check application configuration or contact technical support.  |
| MSS.47010107 | 500 | Third-party application returned an error. | Check whether the operation is correct or contact technical support.  |
| MSS.47010111 | 500 | Starting the dialog failed because the worker has been disconnected. |  Try again or contact technical support.  |
| MSS.47010112 | 500 | Send the dialog message failed. | Contact technical support. |
| MSS.47010119 | 500 | channelRecord of pod communication not found. | Try again or contact technical support.  |
| MSS.47010120 | 500 | Insufficient interaction authorization of iFLYTEK. | Contact the administrator. |
| MSS.47010121 | 500 | Insufficient interaction tokens of iFLYTEK. | Contact the administrator. |
| MSS.47010122 | 500 | Internal RPC communication failed. | Please try again. |
| MSS.47010124 | 500 | Authenticate AIUI configuration failed. | Contact the administrator. |
| MSS.47010125 | 500 | Authenticate Spark configuration failed. | Contact the administrator. |
| MSS.47010126 | 500 | Insufficient access times or authorization tokens of DupDub. | Increase the quota first. |
| MSS.47010136 | 500 | Incorrect configuration in iFLYTEK application scenarios. | Contact the administrator to check whether the language scenario was added in iFLYTEK. |
| MSS.47010141 | 500 | SIS authorization error. | Contact your admin. |
| MSS.47010161 | 500 | Perform operations on OBS failed. | Contact technical support. |
| MSS.47010170 | 500 | Dialog ending timed out. | Contact technical support. |
| MSS.47010200 | 500 | Create the voice transmission thread failed. | Contact technical support. |
| MSS.47010205 | 500 | Verification failed. Try again later. | Verification failed. Try again later. |
| MSS.47015001 | 500 | Connect to the management plane service failed. | Contact technical support. |
| MSS.47015012 | 500 | Media negotiation failed. | Contact technical support to locate and rectify the fault. |
| MSS.47030060 | 500 | Internal handling error. | Contact technical support. |
| MSS.47030061 | 500 | Access the database failed. | Contact technical support. |
| MSS.47030062 | 500 | Call content review failed. | Contact technical support. |
| MSS.47040001 | 500 | Internal handling error. | Contact technical support. |
| MSS.47040002 | 500 | Access the database failed. | Contact technical support. |
| MSS.47040052 | 500 | Obtain the embedding model failed. | Contact technical support. |
| MSS.00020003 | 503 | Execute the SQL statement failed. | Contact technical support. |
| MSS.00020008 | 503 | Connection failed. | Contact technical support. |
| MSS.00021001 | 503 | Connect to IAM failed. | Contact technical support. |
| MSS.00021102 | 503 | Connect to CBC failed. | Contact technical support. |
| MSS.00023002 | 503 | Invalid quota configuration parameters. | Modify the parameters. |

