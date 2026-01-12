;--------------------------------------------
;Write TM code that recognises if input string belongs to L
;L = {a^nb^m: 0 <= n <= 2, 1 <= b <= 2 }, Sigma = {a, b, c}
;L = {a^nb^m: 0 <= n <= 2, 1 <= b <= 2 } = {b, bb, ab, abb, aab, aabb}

;---------------------------------------------
;Current | Current  | New    | Where | New  
;state   | symbol   | Symbol | to go | state |
;---------------------------------------------
   0          *          *       *       s00
; TM cheks if input string contains c at any place
s00           a          a       R       s00
s00           b          b       R       s00
s00           c          c       L       rej
; - The states that moves head at the beginning
; of the input string
s00           _          _       L       s000
s000          a          a       L       s000
s000          b          b       L       s000
s000          _          _       R       s0
;-------------------------------------------
s0            _          _       R       rej

s0            b          b       R       sb
sb            b          b       R       sbb
sb            _          _       R       acc
sb            a          *       R       rej
sb            c          *       R       rej
;---------------------------------------------
sbb           a         _        R       rej
sbb           b         _        R       rej
sbb           c         _        R       rej
sbb           _         _        R       acc
;-------------------------------------------
; The states for the string that start with a
; i.e. ab, abb, aab, aabb
;-------------------------------------------
s0            a          a       R       sa
sa            b          b       R       sab
sab           _          _       R       acc

sab           b          b       R       sabb
sab           a          a       R       rej
sabb          _          _       R       acc
sabb          a          a       R       rej
sabb          b          b       R       rej

; The strings that start from aa: aab, aabb
sa            a          a       R       saa
sa            _          _       R       rej
saa           _          _       R       rej

saa           b          b       R       saab
saab          _          _       R       acc
saab          a          a       R       rej

saab          b          b       R       saabb
saabb         b          b       R       rej
saabb         a          a       R       rej
saabb         _          _       R       acc
;-------------------------------------------
acc          *           *        *     halt-accept
rej          *           *        *     halt-reject

