package platform

import (
	"strings"

	"git.wow.st/gmp/jni"
	"github.com/xmhrnx/giode/v2/system/android"
)

// knownExtension reports whether Android's MimeTypeMap, which the save
// dialog uses, has a type for ext. When it can't tell, it says yes, so
// names stay as they were.
func knownExtension(ext string) bool {
	known := true
	err := android.Java("android/webkit/MimeTypeMap", func(env jni.Env, cls jni.Class) error {
		single, err := jni.CallStaticObjectMethod(env, cls, jni.GetStaticMethodID(env, cls, "getSingleton", "()Landroid/webkit/MimeTypeMap;"))
		if err != nil {
			return err
		}
		known, err = jni.CallBooleanMethod(env, single, jni.GetMethodID(env, cls, "hasExtension", "(Ljava/lang/String;)Z"),
			jni.Value(jni.JavaString(env, strings.ToLower(ext))))
		return err
	})
	return err != nil || known
}
