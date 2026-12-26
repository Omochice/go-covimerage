SCRIPT  /home/user/project/autoload/current.vim
Sourced 1 time
Total time:   0.074273
 Self time:   0.074266

count  total (s)   self (s)
                            " A comment on the first line
    1              0.000006 let s:config = {
                                  \ 'a': 1,
                                  "\ a comment between continuation lines
                                  \ 'b': 2,
                                  \ }
                            
    1              0.000002 function! s:choose(flag) abort
                              let l:list = [
                                    \ 1,
                                    "\ a comment between continuation lines
                                    \ 2,
                                    \ ]
                            
                              " a comment inside a function
                              if a:flag
                                return l:list[0]
                              endif
                              return get(
                                    \ l:list,
                                    \ 1,
                                    \ )
                            endfunction
                            
    1              0.000001 function! s:unused() abort
                              return 0
                            endfunction
                            
    1   0.000012   0.000006 call s:choose(v:true)
    1   0.000005   0.000003 call s:choose(v:true)
100001              0.023064 for s:i in range(100000)
100000              0.030272   let s:last = s:i
100001              0.016475 endfor
    1              0.000002 if exists('s:never')
                              let s:skipped = 1
    1              0.000001 endif

FUNCTION  <SNR>1_unused()
    Defined: ~/project/autoload/current.vim:25
Called 0 times
Total time:   0.000000
 Self time:   0.000000

count  total (s)   self (s)
                              return 0

FUNCTION  <SNR>1_choose()
    Defined: ~/project/autoload/current.vim:8
Called 2 times
Total time:   0.000007
 Self time:   0.000007

count  total (s)   self (s)
    2              0.000002   let l:list = [ 1, 2, ]
                            
                              " a comment inside a function
    2              0.000001   if a:flag
    2              0.000003     return l:list[0]
                              endif
                              return get( l:list, 1, )

FUNCTIONS SORTED ON TOTAL TIME
count  total (s)   self (s)  function
    2   0.000007             <SNR>1_choose()
                             <SNR>1_unused()

FUNCTIONS SORTED ON SELF TIME
count  total (s)   self (s)  function
    2              0.000007  <SNR>1_choose()
                             <SNR>1_unused()

